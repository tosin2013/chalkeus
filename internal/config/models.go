package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ModelNameRE is a model name as forge and OpenCode write it: <provider>/<model> (052).
var ModelNameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._:/-]*$`)

// Models are the models target t's workers may use, in order (052 FR-001): the profile's
// FORGE_MODELS, else forge.env's FORGE_MODEL.
func (c *Config) Models(t Target) []string {
	if len(t.Models) > 0 {
		return append([]string(nil), t.Models...)
	}
	if m := strings.TrimSpace(c.Get("PILOT_MODEL")); m != "" {
		return []string{m}
	}
	return nil
}

// ReferenceModel is the model that builds target t's reference changes (057 research R3): the
// profile's FORGE_REFERENCE_MODEL, then forge.env's, then the second model of Models(t); "" when
// there is none.
func (c *Config) ReferenceModel(t Target) string {
	if t.ReferenceModel != "" {
		return t.ReferenceModel
	}
	if m := strings.TrimSpace(c.Get("PILOT_REFERENCE_MODEL")); m != "" {
		return m
	}
	if ms := c.Models(t); len(ms) > 1 {
		return ms[1]
	}
	return ""
}

// ReferenceModelProblem says why target t's reference model can't be used: a code and a reason,
// or "" when it can. The reference must not share the workers' first model (057 FR-003), and it
// follows the workers' free-model rules (052).
func (c *Config) ReferenceModelProblem(t Target) (code, why string) {
	m, ms := c.ReferenceModel(t), c.Models(t)
	switch {
	case m == "":
		return "REFERENCE_MODEL_SAME", "no reference model: list a second model in FORGE_MODELS or set FORGE_REFERENCE_MODEL; the workers' first model can't write the reference"
	case len(ms) > 0 && m == ms[0]:
		return "REFERENCE_MODEL_SAME", fmt.Sprintf("the reference model %s is the workers' first model; set FORGE_REFERENCE_MODEL to another model", m)
	}
	if w := c.ProviderProblem(m); w != "" {
		return "MODEL_PROVIDER", fmt.Sprintf("FORGE_REFERENCE_MODEL %s: %s", m, w)
	}
	if IsFreeName(m) && t.Private == "on" {
		return "MODEL_FREE_PRIVATE", fmt.Sprintf("%s is a free or contributor model (it may train on requests); target %s is private (FORGE_PRIVATE=on) and never uses one", m, t.Name)
	}
	if IsFreeName(m) && t.FreeModels != "on" {
		return "MODEL_FREE", fmt.Sprintf("%s is a free or contributor model (it may train on requests); set FORGE_ALLOW_FREE_MODELS=on in targets/%s.env to allow it", m, t.Name)
	}
	return "", ""
}

// Provider is one provider of the operator's worker OpenCode config.
type Provider struct {
	ID      string
	KeyFile string // base name of its key file, "" when it has none
	HasBase bool   // settings.baseURL is set (never returned: the model host is private)
}

func (c *Config) modelDoc() (map[string]any, error) {
	raw, err := os.ReadFile(filepath.Join(c.ModelDir, "opencode.json"))
	if err != nil {
		return nil, fmt.Errorf("no worker model config: run `./chalkeus forge import-opencode`")
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("opencode.json is not valid JSON: %v", err)
	}
	return doc, nil
}

func providersOf(doc map[string]any) map[string]any {
	if p, ok := doc["providers"].(map[string]any); ok {
		return p
	}
	p, _ := doc["provider"].(map[string]any) // OpenCode's other spelling
	return p
}

// Providers lists the providers of the operator's worker config, sorted by id.
func (c *Config) Providers() ([]Provider, error) {
	doc, err := c.modelDoc()
	if err != nil {
		return nil, err
	}
	var out []Provider
	for id, raw := range providersOf(doc) {
		p, _ := raw.(map[string]any)
		settings, _ := p["settings"].(map[string]any)
		if settings == nil {
			settings, _ = p["options"].(map[string]any)
		}
		base, _ := settings["baseURL"].(string)
		ref, _ := settings["apiKey"].(string)
		key := ""
		if m := fileRefRE.FindStringSubmatch(ref); m != nil {
			key = filepath.Base(m[1])
		}
		out = append(out, Provider{ID: id, KeyFile: key, HasBase: base != ""})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ProviderProblem says why model m's provider can't be used by a worker ("" when it can): it
// must be in the operator's config with a base URL and a key file that exists (052 FR-006).
func (c *Config) ProviderProblem(m string) string {
	prov, _, ok := strings.Cut(m, "/")
	if !ok {
		return fmt.Sprintf("%s is not <provider>/<model>", m)
	}
	ps, err := c.Providers()
	if err != nil {
		return err.Error()
	}
	for _, p := range ps {
		if p.ID != prov {
			continue
		}
		if !p.HasBase || p.KeyFile == "" {
			return fmt.Sprintf("provider %s has no baseURL or key file reference in opencode.json", prov)
		}
		if _, err := os.Stat(filepath.Join(c.ModelDir, p.KeyFile)); err != nil {
			return fmt.Sprintf("provider %s's key file %s is missing", prov, p.KeyFile)
		}
		return ""
	}
	return fmt.Sprintf("provider %s is not configured: add it with `./chalkeus forge import-opencode … --add` (docs/providers.md)", prov)
}

// IsFreeName is true for model names OpenCode marks free or contributor (they may train on
// requests), whatever the catalogue says about price.
func IsFreeName(m string) bool {
	_, id, _ := strings.Cut(m, "/")
	return strings.HasSuffix(id, "-free") || strings.Contains(id, "-contributor") || strings.HasSuffix(id, ":free")
}

// ModelEntry is the part of a catalogue entry written into a worker's opencode.json.
type ModelEntry struct {
	Name     string
	Context  int
	Output   int
	ToolCall bool
}

// WriteAttemptModelDir writes into dst (created 0700) an opencode.json with only model m's
// provider, `"model": m` and m's entry, plus that provider's key file (0600), and returns the two
// paths (052 FR-003, FR-008, research R1). dst must not exist. The caller removes it once the
// Secret is created.
func (c *Config) WriteAttemptModelDir(m string, e *ModelEntry, dst string) ([]string, error) {
	if why := c.ProviderProblem(m); why != "" {
		return nil, fmt.Errorf("%s", why)
	}
	doc, err := c.modelDoc()
	if err != nil {
		return nil, err
	}
	prov, id, _ := strings.Cut(m, "/")
	all := providersOf(doc)
	p, _ := all[prov].(map[string]any)
	cp := map[string]any{}
	for k, v := range p {
		cp[k] = v
	}
	models := map[string]any{}
	if old, ok := p["models"].(map[string]any); ok {
		if x, ok := old[id]; ok {
			models[id] = x
		}
	}
	if e != nil {
		entry, _ := models[id].(map[string]any)
		if entry == nil {
			entry = map[string]any{}
		}
		if e.Name != "" {
			entry["name"] = e.Name
		}
		if e.Context > 0 || e.Output > 0 {
			entry["limit"] = map[string]any{"context": e.Context, "output": e.Output}
		}
		entry["tool_call"] = e.ToolCall
		models[id] = entry
	} else if _, ok := models[id]; !ok {
		models[id] = map[string]any{}
	}
	cp["models"] = models
	out := map[string]any{}
	for k, v := range doc {
		if k != "providers" && k != "provider" && k != "model" && k != "small_model" {
			out[k] = v
		}
	}
	key := "providers"
	if _, ok := doc["providers"]; !ok {
		if _, ok := doc["provider"]; ok {
			key = "provider"
		}
	}
	out[key] = map[string]any{prov: cp}
	out["model"] = m
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, err
	}
	var kf string
	ps, _ := c.Providers()
	for _, x := range ps {
		if x.ID == prov {
			kf = x.KeyFile
		}
	}
	if err := os.Mkdir(dst, 0o700); err != nil {
		return nil, err
	}
	cfgPath, keyPath := filepath.Join(dst, "opencode.json"), filepath.Join(dst, kf)
	if err := os.WriteFile(cfgPath, append(raw, '\n'), 0o600); err != nil {
		return nil, err
	}
	key2, err := os.ReadFile(filepath.Join(c.ModelDir, kf))
	if err != nil {
		return nil, fmt.Errorf("provider %s's key file %s: %v", prov, kf, err)
	}
	if err := os.WriteFile(keyPath, key2, 0o600); err != nil {
		return nil, err
	}
	return []string{cfgPath, keyPath}, nil
}
