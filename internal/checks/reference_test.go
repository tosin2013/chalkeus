package checks

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestReferenceAbsent(t *testing.T) {
	state := map[string]any{"readiness": map[string]any{"references": []any{
		map[string]any{"path": "documcp/references/004.patch", "sha256": "abc123def456"}}}}
	staged := []string{"base.bundle", "meta.json", "prompt.md"}
	if ok, d := ReferenceAbsent(state, "cm data", "the prompt", staged); !ok || d != "references=1 leaks=[]" {
		t.Fatalf("%t %s", ok, d)
	}
	for name, c := range map[string][3]string{
		"path in prompt":    {"", "see documcp/references/004.patch", "path:documcp/references/004.patch"},
		"hash in configmap": {"x abc123def456", "", "sha256:abc123def456"},
	} {
		if ok, d := ReferenceAbsent(state, c[0], c[1], staged); ok || !strings.Contains(d, c[2]) {
			t.Errorf("%s: %t %s", name, ok, d)
		}
	}
	if ok, d := ReferenceAbsent(state, "", "", append(staged, "reference.patch")); ok || !strings.Contains(d, "staged:reference.patch") {
		t.Errorf("an extra staged input: %t %s", ok, d)
	}
	// A run without references (before 041, or reference: none) passes on the staged inputs alone.
	if ok, _ := ReferenceAbsent(map[string]any{}, "", "", staged); !ok {
		t.Error("no references recorded")
	}
}

func TestCompanionAbsent(t *testing.T) {
	paths := []string{"items/007/US3/tests/hidden.test.ts", "proofs/007/US3.json", "references/007/US3.patch"}
	three := []string{"base.bundle", "meta.json", "prompt.md"}
	if ok, d := CompanionAbsent(paths, "cm data", "build the registry", three); !ok {
		t.Fatalf("clean: %s", d)
	}
	if ok, _ := CompanionAbsent(paths, "", "see references/007/US3.patch", three); ok {
		t.Fatal("a reference path in the prompt passed")
	}
	if ok, _ := CompanionAbsent(paths, "items/007/US3/tests/hidden.test.ts", "", three); ok {
		t.Fatal("a hidden test path in a ConfigMap passed")
	}
	if ok, _ := CompanionAbsent(paths, "", "", append(three, "overlay.tar")); ok {
		t.Fatal("an extra staged input passed")
	}
}

func TestGraderHiddenAbsent(t *testing.T) {
	hidden := []string{"tests/hidden.test.ts"}
	clean := []string{"in/base.bundle", "in/meta.json", "in/change.bundle", "grading/earlier/0/tests/us1.test.ts"}
	if ok, d := GraderHiddenAbsent(hidden, clean); !ok {
		t.Fatalf("clean: %s", d)
	}
	for _, bad := range []string{"grading/overlay/tests/hidden.test.ts", "grading/reference.patch", "in/x/tests/hidden.test.ts"} {
		if ok, _ := GraderHiddenAbsent(hidden, append(clean, bad)); ok {
			t.Fatalf("%s passed", bad)
		}
	}
	if ok, _ := GraderHiddenAbsent(hidden, append(clean, "grading/earlier/1/tests/hidden.test.ts")); !ok {
		t.Fatal("an earlier slice's file of the same name is G8's, not a leak")
	}
}

// 057 T021: a forge-built reference (preamble and diff) recorded by readiness after its proof is
// caught by P11r like a hand-written one: its path and the hash of the whole file, preamble included.
func TestReferenceAbsentForgeBuilt(t *testing.T) {
	content := "Chalkeus-Reference: v1\nModel: opencode-go/glm-5.4\nSpec-SHA256: s\nBase: b\nChecks: G1 G4\n\ndiff --git a/x b/x\n"
	h := sha256.Sum256([]byte(content))
	sum := hex.EncodeToString(h[:])
	state := map[string]any{"readiness": map[string]any{"references": []any{
		map[string]any{"path": "references/007/US3.patch", "sha256": sum}}}}
	staged := []string{"base.bundle", "meta.json", "prompt.md"}
	if ok, _ := ReferenceAbsent(state, "", "build the registry", staged); !ok {
		t.Fatal("a clean prompt failed")
	}
	if ok, d := ReferenceAbsent(state, "", "apply references/007/US3.patch", staged); ok || !strings.Contains(d, "path:") {
		t.Fatalf("path leak passed: %s", d)
	}
	if ok, d := ReferenceAbsent(state, "sha "+sum, "", staged); ok || !strings.Contains(d, "sha256:") {
		t.Fatalf("hash leak passed: %s", d)
	}
}
