// Package catalog reads OpenCode's public model catalogue (models.opencode.ai) for 052: which
// models a provider offers, whether they call tools, their limits and status. Only the
// operator's forge fetches it; workers never do (OPENCODE_DISABLE_MODELS_FETCH stays).
package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/tosin2013/chalkeus/internal/config"
)

// URL is the catalogue's address.
const URL = "https://models.opencode.ai/api.json"

// maxSize bounds a download (about 7 MB on 2026-12-14).
const maxSize = 64 << 20

// Entry is one model as forge uses it.
type Entry struct {
	Provider    string  `json:"provider"`
	ID          string  `json:"id"`
	Name        string  `json:"name,omitempty"`
	ToolCall    bool    `json:"tool_call"`
	Context     int     `json:"context,omitempty"`
	Output      int     `json:"output,omitempty"`
	Status      string  `json:"status,omitempty"` // deprecated, beta, alpha or ""
	ReleaseDate string  `json:"release_date,omitempty"`
	InputCost   float64 `json:"input_cost"`
	OutputCost  float64 `json:"output_cost"`
	Priced      bool    `json:"priced"` // the catalogue gives a cost (a missing cost is not "free")
}

// Model is the entry's <provider>/<model> name.
func (e Entry) Model() string { return e.Provider + "/" + e.ID }

// Free is true for a model that costs nothing or is named free or contributor: such models may
// train on requests (roadmap 020 notes), so a target opts in.
func (e Entry) Free() bool {
	return config.IsFreeName(e.Model()) || (e.Priced && e.InputCost == 0 && e.OutputCost == 0)
}

// Deprecated is the catalogue's own status.
func (e Entry) Deprecated() bool { return e.Status == "deprecated" }

// ConfigEntry is what a worker's opencode.json carries for the model.
func (e Entry) ConfigEntry() *config.ModelEntry {
	return &config.ModelEntry{Name: e.Name, Context: e.Context, Output: e.Output, ToolCall: e.ToolCall}
}

// Catalog is a parsed catalogue and where it came from.
type Catalog struct {
	Fetched time.Time
	Source  string // "network" or "cache"
	models  map[string]Entry
	byProv  map[string][]string
}

// Lookup finds <provider>/<model>.
func (c *Catalog) Lookup(model string) (Entry, bool) {
	if c == nil {
		return Entry{}, false
	}
	e, ok := c.models[model]
	return e, ok
}

// Provider lists one provider's models, sorted by id.
func (c *Catalog) Provider(p string) []Entry {
	var out []Entry
	for _, k := range c.byProv[p] {
		out = append(out, c.models[k])
	}
	return out
}

// Parse reads the catalogue's JSON: {provider: {models: {id: {...}}}}.
func Parse(raw []byte) (*Catalog, error) {
	var doc map[string]struct {
		Models map[string]struct {
			Name        string `json:"name"`
			ToolCall    bool   `json:"tool_call"`
			Status      string `json:"status"`
			ReleaseDate string `json:"release_date"`
			Limit       struct {
				Context int `json:"context"`
				Output  int `json:"output"`
			} `json:"limit"`
			Cost *struct {
				Input  float64 `json:"input"`
				Output float64 `json:"output"`
			} `json:"cost"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("the model catalogue is not valid JSON: %v", err)
	}
	c := &Catalog{models: map[string]Entry{}, byProv: map[string][]string{}}
	for p, pv := range doc {
		for id, m := range pv.Models {
			e := Entry{Provider: p, ID: id, Name: m.Name, ToolCall: m.ToolCall, Context: m.Limit.Context, Output: m.Limit.Output,
				Status: m.Status, ReleaseDate: m.ReleaseDate}
			if m.Cost != nil {
				e.InputCost, e.OutputCost, e.Priced = m.Cost.Input, m.Cost.Output, true
			}
			c.models[e.Model()] = e
			c.byProv[p] = append(c.byProv[p], e.Model())
		}
		sort.Strings(c.byProv[p])
	}
	return c, nil
}

// Dir is where the operator's copy lives: <config>/catalog.
func Dir(cfg *config.Config) string { return filepath.Join(cfg.ConfigDir, "catalog") }

// Load fetches the catalogue (when fetch is true) and saves it, else (or when the fetch fails)
// reads the saved copy. warn says why a saved copy was used, with its age.
func Load(ctx context.Context, cfg *config.Config, fetch bool) (c *Catalog, warn string, err error) {
	path := filepath.Join(Dir(cfg), "api.json")
	if fetch {
		raw, ferr := download(ctx)
		if ferr == nil {
			if c, err = Parse(raw); err == nil {
				c.Fetched, c.Source = time.Now().UTC(), "network"
				_ = os.MkdirAll(Dir(cfg), 0o700)
				_ = os.WriteFile(path, raw, 0o600)
				return c, "", nil
			}
			ferr = err
		}
		warn = fmt.Sprintf("couldn't fetch the model catalogue (%v)", ferr)
	}
	raw, rerr := os.ReadFile(path)
	if rerr != nil {
		if warn == "" {
			warn = "no saved model catalogue"
		}
		return nil, warn, fmt.Errorf("%s and no saved copy: run `./chalkeus forge models --available` with network access", warn)
	}
	st, _ := os.Stat(path)
	if c, err = Parse(raw); err != nil {
		return nil, warn, err
	}
	c.Fetched, c.Source = st.ModTime().UTC(), "cache"
	if warn != "" {
		warn += fmt.Sprintf("; using the saved copy from %s", c.Fetched.Format(time.RFC3339))
	}
	return c, warn, nil
}

// download is replaceable in tests.
var download = func(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "chalkeus-forge")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxSize {
		return nil, fmt.Errorf("larger than %d MB", maxSize>>20)
	}
	return raw, nil
}

// Snapshot is the part of the catalogue a run used, kept in its evidence as catalog.json. It holds
// no address: the catalogue's host is also a model host, and AU08 refuses model hosts in evidence
// (the catalogue is always URL).
type Snapshot struct {
	FetchedAt string           `json:"fetched_at"`
	Source    string           `json:"source"`
	Entries   map[string]Entry `json:"entries"`
}

// SnapshotOf keeps the entries of models.
func (c *Catalog) SnapshotOf(models []string) Snapshot {
	s := Snapshot{FetchedAt: c.Fetched.Format(time.RFC3339), Source: c.Source, Entries: map[string]Entry{}}
	for _, m := range models {
		if e, ok := c.models[m]; ok {
			s.Entries[m] = e
		}
	}
	return s
}
