package api

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/tara-vision/taraengine/internal/pull"
	"github.com/tara-vision/taraengine/internal/registry"
)

// splitParts are the three parts of the split test model, in order.
var splitParts = []string{"split-00001-of-00003.gguf", "split-00002-of-00003.gguf", "split-00003-of-00003.gguf"}

// withSplitEntry adds a catalog entry whose weights come in three parts, and teaches the fake fetcher each part.
func withSplitEntry(t *testing.T) func(*Deps) {
	t.Helper()
	return func(d *Deps) {
		sums := []string{strings.Repeat("1", 64), strings.Repeat("2", 64), strings.Repeat("3", 64)}
		body := `entries:
  - name: split:1b
    family: split
    hf_repo: org/split
    file: ` + splitParts[0] + `
    sha256: ` + sums[0] + `
    size: 10
    tier: "16"
    parts:
      - file: ` + splitParts[1] + `
        sha256: ` + sums[1] + `
        size: 20
      - file: ` + splitParts[2] + `
        sha256: ` + sums[2] + `
        size: 30
`
		extra, err := registry.Parse([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		d.Catalog.Registry.Entries = append(d.Catalog.Registry.Entries, extra.Entries...)
		f := d.Fetcher.(*fakeFetcher)
		for i, file := range splitParts {
			f.artifacts["org/split/"+file] = pull.Artifact{Repo: "org/split", File: file, Size: 64, SHA256: sums[i]}
		}
	}
}

func TestPullFetchesEveryPartOfASplitModel(t *testing.T) {
	h := newHarness(t, "", withSplitEntry(t))
	h.fetcher.fail = splitParts[2]
	if _, events := pullEvents(t, h, "split:1b"); events[len(events)-1].Stage != "error" {
		t.Fatalf("a pull whose last part fails must end in an error: %+v", events[len(events)-1])
	}
	it, _, err := h.cat.Find("split:1b")
	if err != nil {
		t.Fatal(err)
	}
	if it.Pulled {
		t.Fatal("pulled with its last part missing")
	}
	kept := h.cat.Store.Path("org/split", splitParts[1])
	if err := os.WriteFile(kept, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.fetcher.fail = ""
	if status, events := pullEvents(t, h, "split:1b"); status != http.StatusOK {
		t.Fatalf("pull again: %d %v", status, events)
	}
	for _, file := range splitParts {
		if !h.cat.Store.Exists("org/split", file) {
			t.Errorf("%s is missing after the pull", file)
		}
	}
	if info, err := os.Stat(kept); err != nil || info.Size() != 1 {
		t.Errorf("part 2 was in place and must not be fetched again: %v %v", info, err)
	}
}

func TestRemoveDeletesEveryPart(t *testing.T) {
	h := newHarness(t, "", withSplitEntry(t))
	pulled(t, h, "split:1b")
	if resp, data := h.do(t, http.MethodDelete, "/api/models/split:1b", "", nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d %s", resp.StatusCode, data)
	}
	for _, file := range splitParts {
		if h.cat.Store.Exists("org/split", file) {
			t.Errorf("%s survived the delete", file)
		}
	}
}

func TestDeleteRemovesTheFilesOfASplitPullThatFailedPartway(t *testing.T) {
	h := newHarness(t, "", withSplitEntry(t))
	h.fetcher.fail = splitParts[2]
	pullEvents(t, h, "split:1b")
	if !h.cat.Store.Exists("org/split", splitParts[0]) || !h.cat.Store.Exists("org/split", splitParts[1]) ||
		h.cat.Store.Exists("org/split", splitParts[2]) {
		t.Fatal("the failed pull must leave parts 1 and 2 in place and part 3 missing")
	}
	if resp, data := h.do(t, http.MethodDelete, "/api/models/split:1b", "", nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete of a half-pulled split model: %d %s: its parts must be removable", resp.StatusCode, data)
	}
	for _, file := range splitParts {
		if h.cat.Store.Exists("org/split", file) {
			t.Errorf("%s survived the delete", file)
		}
	}
}
