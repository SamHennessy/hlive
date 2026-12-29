package site_test

import (
	"flag"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/SamHennessy/hlive/hlivedocs/site"
)

var update = flag.Bool("update", false, "write the plugin's reference docs")

const skillDir = "../../plugin/skills/hlive-docs"

// TestReference fails if the plugin's copy of the docs isn't the same as the site's pages.
func TestReference(t *testing.T) {
	files, err := site.Reference()
	if err != nil {
		t.Fatal(err)
	}

	if *update {
		if err := os.RemoveAll(skillDir); err != nil {
			t.Fatal(err)
		}

		for name, content := range files {
			file := filepath.Join(skillDir, name)
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	const stale = "run `make docs` in hlivedocs"

	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(skillDir, name))
		if err != nil || string(got) != want {
			t.Errorf("%s is out of date, %s", name, stale)
		}
	}

	err = filepath.WalkDir(skillDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		name, err := filepath.Rel(skillDir, path)
		if _, ok := files[filepath.ToSlash(name)]; !ok {
			t.Errorf("%s isn't a page any more, %s", name, stale)
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReferenceLinks(t *testing.T) {
	files, err := site.Reference()
	if err != nil {
		t.Fatal(err)
	}

	links := regexp.MustCompile(`\]\(([^)#:]+\.md)\)`)

	for name, content := range files {
		for _, m := range links.FindAllStringSubmatch(content, -1) {
			if target := path.Join(path.Dir(name), m[1]); files[target] == "" {
				t.Errorf("%s links to %s, which isn't there", name, m[1])
			}
		}
	}
}

// TestLLMs checks that every page that llms.txt lists is served, and that the pages link to each other.
func TestLLMs(t *testing.T) {
	files, err := site.LLMs()
	if err != nil {
		t.Fatal(err)
	}

	index := files[site.LLMsPath]
	if index == "" {
		t.Fatal("no " + site.LLMsPath)
	}

	links := regexp.MustCompile(`\]\(https://hlive\.thefam\.uk(/llms[^)#]*)\)`)

	listed := links.FindAllStringSubmatch(index, -1)
	if len(listed) < 10 {
		t.Errorf("%s lists %d pages, expected more", site.LLMsPath, len(listed))
	}

	for name, content := range files {
		for _, m := range links.FindAllStringSubmatch(content, -1) {
			if files[m[1]] == "" {
				t.Errorf("%s links to %s, which isn't there", name, m[1])
			}
		}
	}
}
