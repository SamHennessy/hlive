package hlive

import (
	"slices"
	"sort"
	"strconv"
)

// kids diffs the children of a tag.
//
// The browser applies the diffs one at a time, so each position has to allow for the ones before it. First we get the
// right nodes in the right order, and then we update them.
func (d *Differ) kids(out *[]Diff, selector, path string, oldKids, newKids []any) error {
	kidPath := func(i int) string { return path + ">" + strconv.Itoa(i) }

	// Most tags only have text, or a single tag, that can't have been moved
	if len(oldKids) == 1 && len(newKids) == 1 {
		return d.trees(out, selector, kidPath(0), oldKids[0], newKids[0])
	}

	if len(oldKids) == 0 && len(newKids) == 0 {
		return nil
	}

	oldIndexes, moved := matchKids(oldKids, newKids)

	// Start at the end, so that a delete doesn't change the position of the next one
	kept := make([]bool, len(oldKids))
	for i := 0; i < len(oldIndexes); i++ {
		if oldIndexes[i] != noMatch {
			kept[oldIndexes[i]] = true
		}
	}

	for i := len(oldKids) - 1; i >= 0; i-- {
		if !kept[i] {
			*out = append(*out, Diff{Root: selector, Path: kidPath(i), Type: DiffDelete, Old: oldKids[i]})
		}
	}

	// What the browser has now, as indexes of oldKids
	browser := make([]int, 0, len(newKids))
	for i := 0; i < len(kept); i++ {
		if kept[i] {
			browser = append(browser, i)
		}
	}

	// Position in the browser of the last new kid we looked at
	last := -1

	for i := 0; i < len(newKids); i++ {
		oldIndex := oldIndexes[i]

		switch {
		case oldIndex == noMatch:
			last++
			browser = slices.Insert(browser, last, noMatch)
			*out = append(*out, diffCreate(selector, kidPath(last), newKids[i])...)
		case moved[i]:
			from := slices.Index(browser, oldIndex)
			browser = slices.Delete(browser, from, from+1)

			if from > last {
				last++
			}

			browser = slices.Insert(browser, last, oldIndex)
			*out = append(*out, Diff{Root: selector, Path: kidPath(from), Type: DiffMove, Index: last})
		default:
			// Skip any that are going to be moved
			for last++; browser[last] != oldIndex; {
				last++
			}
		}
	}

	for i := 0; i < len(newKids); i++ {
		if oldIndexes[i] == noMatch {
			continue
		}

		if err := d.trees(out, selector, kidPath(i), oldKids[oldIndexes[i]], newKids[i]); err != nil {
			return err
		}
	}

	return nil
}

const noMatch = -1

// matchKids finds the old kid that each new kid will be an update of, or noMatch if it needs to be created. It also returns
// which of them have to be moved.
//
// Components are matched by their ID. That's not possible for anything else, so what's between those is matched by its
// position.
func matchKids(oldKids, newKids []any) ([]int, []bool) {
	oldIndexes := make([]int, len(newKids))
	moved := make([]bool, len(newKids))

	for i := 0; i < len(oldIndexes); i++ {
		oldIndexes[i] = noMatch
	}

	oldIDs, newIDs := kidIDs(oldKids), kidIDs(newKids)

	for id, i := range newIDs {
		if oldIndex, exists := oldIDs[id]; exists {
			oldIndexes[i] = oldIndex
			moved[i] = true
		}
	}

	// used stops an old kid that's been moved from being matched again
	used := make([]bool, len(oldKids))
	for i := 0; i < len(oldIndexes); i++ {
		if oldIndexes[i] != noMatch {
			used[oldIndexes[i]] = true
		}
	}

	oldStart, newStart := 0, 0

	for _, i := range longestInOrder(oldIndexes) {
		moved[i] = false

		matchBetween(oldKids, newKids, oldStart, oldIndexes[i], newStart, i, used, oldIndexes)

		oldStart, newStart = oldIndexes[i]+1, i+1
	}

	matchBetween(oldKids, newKids, oldStart, len(oldKids), newStart, len(newKids), used, oldIndexes)

	return oldIndexes, moved
}

// matchBetween matches the kids that haven't been matched by ID, in part of the lists.
//
// A new component can be matched with an old one that has a different ID. They're often the same thing, made again for each
// render. Keeping the element in the browser means that the user doesn't lose focus, or what they've typed.
func matchBetween(
	oldKids, newKids []any, oldStart, oldEnd, newStart, newEnd int, used []bool, oldIndexes []int,
) {
	var olds, news []int

	for i := oldStart; i < oldEnd; i++ {
		if !used[i] {
			olds = append(olds, i)
		}
	}

	for i := newStart; i < newEnd; i++ {
		if oldIndexes[i] == noMatch {
			news = append(news, i)
		}
	}

	// If it's only components that have been added or removed, don't let that change the siblings around them. We can't be
	// any less strict, as creating an element again isn't always harmless. A script would run twice.
	oldPlain, newPlain := plainKids(oldKids, olds), plainKids(newKids, news)
	if !slices.EqualFunc(oldPlain, newPlain, func(i, j int) bool { return sameKind(oldKids[olds[i]], newKids[news[j]]) }) {
		matchByPosition(olds, news, oldIndexes)

		return
	}

	oldStart, newStart = 0, 0

	for i := 0; i < len(oldPlain); i++ {
		oldIndexes[news[newPlain[i]]] = olds[oldPlain[i]]

		matchByPosition(olds[oldStart:oldPlain[i]], news[newStart:newPlain[i]], oldIndexes)

		oldStart, newStart = oldPlain[i]+1, newPlain[i]+1
	}

	matchByPosition(olds[oldStart:], news[newStart:], oldIndexes)
}

func matchByPosition(olds, news, oldIndexes []int) {
	for i := 0; i < len(olds) && i < len(news); i++ {
		oldIndexes[news[i]] = olds[i]
	}
}

// plainKids returns the positions, in indexes, of the kids that aren't components.
func plainKids(kids []any, indexes []int) []int {
	var plain []int

	for i := 0; i < len(indexes); i++ {
		if kidID(kids[indexes[i]]) == "" {
			plain = append(plain, i)
		}
	}

	return plain
}

// sameKind is true for nodes of the same type and, for tags, with the same name.
func sameKind(oldKid, newKid any) bool {
	if !diffTreeNodeTypeMatch(oldKid, newKid) {
		return false
	}

	oldTag, ok := oldKid.(Tagger)
	if !ok {
		return true
	}

	newTag, _ := newKid.(Tagger)

	return oldTag.GetName() == newTag.GetName()
}

func kidID(kid any) string {
	tag, ok := kid.(Tagger)
	if !ok {
		return ""
	}

	// Don't make a copy of the attributes
	if t, ok := tag.(*Tag); ok {
		t.mu.RLock()
		defer t.mu.RUnlock()

		if attr := findAttr(t.attributes, AttrID); attr != nil {
			return attr.GetValue()
		}

		return ""
	}

	attrs := tag.GetAttributes()
	for i := 0; i < len(attrs); i++ {
		if attrs[i].GetName() == AttrID {
			return attrs[i].GetValue()
		}
	}

	return ""
}

// kidIDs returns the index of each component. If one is in the list more than once then we can't use its ID.
func kidIDs(kids []any) map[string]int {
	var ids map[string]int

	var duplicates []string

	for i := 0; i < len(kids); i++ {
		id := kidID(kids[i])
		if id == "" {
			continue
		}

		if ids == nil {
			ids = make(map[string]int, len(kids))
		}

		if _, exists := ids[id]; exists {
			duplicates = append(duplicates, id)
		}

		ids[id] = i
	}

	for i := 0; i < len(duplicates); i++ {
		delete(ids, duplicates[i])
	}

	return ids
}

// longestInOrder returns the positions of the most values that are already in order, ignoring noMatch. If those stay where
// they are then we'll move as few as possible.
func longestInOrder(values []int) []int {
	var (
		// The position of the lowest value that ends a run of each length
		ends []int
		// The position of the value before this one in its run
		previous = make([]int, len(values))
	)

	for i := 0; i < len(values); i++ {
		if values[i] == noMatch {
			continue
		}

		length := sort.Search(len(ends), func(j int) bool { return values[ends[j]] >= values[i] })

		previous[i] = noMatch
		if length > 0 {
			previous[i] = ends[length-1]
		}

		if length == len(ends) {
			ends = append(ends, i)
		} else {
			ends[length] = i
		}
	}

	if len(ends) == 0 {
		return nil
	}

	run := make([]int, len(ends))
	for i, at := len(run)-1, ends[len(ends)-1]; i >= 0; i-- {
		run[i] = at
		at = previous[at]
	}

	return run
}
