package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
)

func testCatalog(t *testing.T) *Catalog {
	t.Helper()
	raw, err := os.ReadFile("testdata/api.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParseAndFlags(t *testing.T) {
	c := testCatalog(t)
	e, ok := c.Lookup("opencode-go/glm-5.4")
	if !ok || !e.ToolCall || e.Context != 200000 || e.Free() || e.Deprecated() {
		t.Fatalf("glm: %+v %v", e, ok)
	}
	if e, _ := c.Lookup("opencode-go/beam-free"); !e.Free() {
		t.Fatalf("beam-free should be free: %+v", e)
	}
	if e, _ := c.Lookup("opencode-go/old-model"); !e.Deprecated() {
		t.Fatalf("old-model should be deprecated")
	}
	if e, _ := c.Lookup("opencode-go/no-tools"); e.ToolCall {
		t.Fatalf("no-tools calls tools?")
	}
	if _, ok := c.Lookup("opencode-go/missing"); ok {
		t.Fatal("missing model found")
	}
	if got := len(c.Provider("opencode-go")); got != 4 {
		t.Fatalf("opencode-go models = %d", got)
	}
	s := c.SnapshotOf([]string{"deepseek/deepseek-v4-pro", "x/y"})
	if len(s.Entries) != 1 {
		t.Fatalf("snapshot: %+v", s)
	}
	// The snapshot goes into evidence; the catalogue's host is a model host there (AU08).
	raw, _ := json.Marshal(s)
	if strings.Contains(string(raw), "://") || strings.Contains(string(raw), "opencode.ai") {
		t.Fatalf("the snapshot holds an address: %s", raw)
	}
}

func TestUnpricedIsNotFree(t *testing.T) {
	c, err := Parse([]byte(`{"p":{"models":{"m":{"id":"m","tool_call":true}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := c.Lookup("p/m"); e.Free() {
		t.Fatal("a model without a cost must not count as free")
	}
}

func TestLoadSavesAndFallsBack(t *testing.T) {
	cfg := &config.Config{ConfigDir: t.TempDir()}
	raw, _ := os.ReadFile("testdata/api.json")
	old := download
	defer func() { download = old }()
	download = func(context.Context) ([]byte, error) { return raw, nil }
	c, warn, err := Load(context.Background(), cfg, true)
	if err != nil || warn != "" || c.Source != "network" {
		t.Fatalf("fetch: %v %q %+v", err, warn, c)
	}
	if _, err := os.Stat(filepath.Join(Dir(cfg), "api.json")); err != nil {
		t.Fatal("not saved")
	}
	download = func(context.Context) ([]byte, error) { return nil, errors.New("offline") }
	c, warn, err = Load(context.Background(), cfg, true)
	if err != nil || c.Source != "cache" || warn == "" {
		t.Fatalf("fallback: %v %q", err, warn)
	}
	empty := &config.Config{ConfigDir: t.TempDir()}
	if _, _, err := Load(context.Background(), empty, true); err == nil {
		t.Fatal("want an error with no network and no copy")
	}
}
