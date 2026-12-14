package prompt

import (
	"strings"
	"testing"
)

func TestWithPreviousAttempt(t *testing.T) {
	base, err := BuildItem(Item{Spec: "# Feature\nspec text", Tasks: "- [ ] T001 do it", TasksPath: "specs/x/tasks.md",
		AllowedPaths: []string{"src/*"}, Toolchain: "node24", TestCommand: "npm test", Slice: "US1", SlicePhases: []string{"Phase 3: US1"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := WithPreviousAttempt(base, ""); got != base {
		t.Fatal("an empty section must leave the prompt unchanged")
	}
	sec := "\n# Previous attempt\n\nAttempt 1 of this item did not pass.\n"
	got := WithPreviousAttempt(base, sec)
	if !strings.HasPrefix(got, strings.TrimRight(base, "\n")) {
		t.Fatal("the prompt before the section must be unchanged")
	}
	if !strings.HasSuffix(got, "\n# Previous attempt\n\nAttempt 1 of this item did not pass.\n") {
		t.Fatalf("section not at the end:\n%s", got)
	}
	if strings.Index(got, "# Previous attempt") < strings.Index(got, "# This run: slice US1") {
		t.Fatal("the section must come after the slice section")
	}
	if !strings.Contains(got, sec) {
		t.Fatal("the section must appear byte for byte")
	}
}
