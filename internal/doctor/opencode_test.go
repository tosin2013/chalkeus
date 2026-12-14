package doctor

import (
	"errors"
	"strings"
	"testing"
)

func TestOpenCodeHostRow(t *testing.T) {
	for _, c := range []struct{ host, want, has string }{
		{"opencode v2.5.1", Pass, "same as the worker"},
		{"opencode v2.4.0", Warn, "opencode upgrade"},
		{"opencode v2.6.0", Warn, "move the worker's pin"},
		{"", Info, "isn't installed"},
	} {
		st, det := OpenCodeHostRow(c.host, "2.5.1")
		if st != c.want || !strings.Contains(det, c.has) {
			t.Errorf("%q: %s %s", c.host, st, det)
		}
	}
}

func TestOpenCodeLatestRow(t *testing.T) {
	if st, _ := OpenCodeLatestRow("2.5.1", "v2.5.1", nil); st != Pass {
		t.Fatal(st)
	}
	if st, det := OpenCodeLatestRow("2.5.1", "v2.10.0", nil); st != Warn || !strings.Contains(det, "v2.10.0") {
		t.Fatal(st, det)
	}
	if st, _ := OpenCodeLatestRow("2.5.1", "v2.4.9", nil); st != Pass {
		t.Fatal("an older latest is not newer")
	}
	if st, _ := OpenCodeLatestRow("2.5.1", "", errors.New("offline")); st != Info {
		t.Fatal(st)
	}
}
