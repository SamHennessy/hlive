package hliveobserver

// Based on github.com/jfyne/live/observer, see LICENSE-jfyne-live.txt

import (
	"bytes"
	"cmp"
	"fmt"
	"hash/fnv"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
)

// Categories of goroutine
const (
	categoryHLive   = "hlive"
	categoryHTTP    = "net/http"
	categoryRuntime = "runtime"
	categoryOther   = "other"
)

// goroutineGroup is the goroutines that have the same stack.
type goroutineGroup struct {
	// ID is made from the stack, so it's the same each time
	id       string
	count    int
	function string
	// The last part of the file's path, and the line
	location string
	category string
	stack    string
}

// collectGoroutines returns the goroutines grouped by stack, the biggest group first, and how many there are.
func collectGoroutines() ([]goroutineGroup, int) {
	var buf bytes.Buffer

	if err := pprof.Lookup("goroutine").WriteTo(&buf, 1); err != nil {
		return nil, 0
	}

	return parseGoroutines(buf.String())
}

type stackFrame struct {
	function string
	file     string
}

func parseGoroutines(profile string) ([]goroutineGroup, int) {
	var (
		groups []goroutineGroup
		frames []stackFrame
		count  int
		total  int
	)

	flush := func() {
		if count > 0 && len(frames) != 0 {
			groups = append(groups, newGoroutineGroup(count, frames))
			total += count
		}

		count, frames = 0, nil
	}

	for line := range strings.Lines(profile) {
		line = strings.TrimRight(line, "\r\n")

		// The start of a group, "3 @ 0x1 0x2"
		if number, _, found := strings.Cut(line, " @ "); found {
			if n, err := strconv.Atoi(number); err == nil {
				flush()

				count = n

				continue
			}
		}

		if frame, ok := parseFrame(line); ok {
			frames = append(frames, frame)
		}
	}

	flush()

	slices.SortFunc(groups, func(a, b goroutineGroup) int {
		return cmp.Or(cmp.Compare(b.count, a.count), strings.Compare(a.function, b.function), strings.Compare(a.id, b.id))
	})

	return groups, total
}

// parseFrame reads a line like "#\t0x1\tmain.main+0x2\t/src/main.go:3".
func parseFrame(line string) (stackFrame, bool) {
	rest, found := strings.CutPrefix(line, "#\t")
	if !found {
		return stackFrame{}, false
	}

	fields := strings.FieldsFunc(rest, func(r rune) bool { return r == '\t' })
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}

	fields = slices.DeleteFunc(fields, func(f string) bool { return f == "" })
	if len(fields) != 0 && strings.HasPrefix(fields[0], "0x") {
		fields = fields[1:]
	}

	if len(fields) == 0 {
		return stackFrame{}, false
	}

	frame := stackFrame{function: fields[0]}
	if i := strings.LastIndex(frame.function, "+0x"); i > 0 {
		frame.function = frame.function[:i]
	}

	if len(fields) > 1 {
		frame.file = fields[1]
	}

	return frame, true
}

func newGoroutineGroup(count int, frames []stackFrame) goroutineGroup {
	hash := fnv.New32a()

	var stack strings.Builder

	// The first frame that isn't part of Go's plumbing says the most
	top := frames[0]
	found := false

	for _, frame := range frames {
		fmt.Fprintf(hash, "%s|%s\n", frame.function, frame.file)
		fmt.Fprintf(&stack, "%s\n    %s\n", frame.function, frame.file)

		if !found && !isPlumbing(frame.function) {
			top, found = frame, true
		}
	}

	return goroutineGroup{
		id:       fmt.Sprintf("%08x", hash.Sum32()),
		count:    count,
		function: top.function,
		location: shortLocation(top.file),
		category: goroutineCategory(frames),
		stack:    stack.String(),
	}
}

func isPlumbing(function string) bool {
	for _, prefix := range []string{"runtime.", "sync.", "internal/", "syscall."} {
		if strings.HasPrefix(function, prefix) {
			return true
		}
	}

	return false
}

func shortLocation(file string) string {
	parts := strings.Split(strings.ReplaceAll(file, `\`, "/"), "/")

	return strings.Join(parts[max(len(parts)-2, 0):], "/") //nolint:mnd // the directory and file
}

func goroutineCategory(frames []stackFrame) string {
	has := func(prefixes ...string) bool {
		return slices.ContainsFunc(frames, func(f stackFrame) bool {
			return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(f.function, p) })
		})
	}

	const module = "github.com/SamHennessy/hlive"

	switch {
	case has(module+".", module+"/hlivekit.", module+"/hliveobserver."):
		return categoryHLive
	case has("net/http."):
		return categoryHTTP
	case !slices.ContainsFunc(frames, func(f stackFrame) bool { return !isPlumbing(f.function) }):
		return categoryRuntime
	}

	return categoryOther
}
