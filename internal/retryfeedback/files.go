package retryfeedback

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
)

// Evidence file names in the described attempt's folder (contracts/previous-attempt.md).
const (
	TextFile = "retry-feedback.md"
	JSONFile = "retry-feedback.json"
)

// WriteFiles keeps the summary in the attempt's evidence: the text alone, and every field.
func WriteFiles(attemptDir string, s Summary) error {
	if err := os.WriteFile(filepath.Join(attemptDir, TextFile), []byte(s.Text), 0o644); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(attemptDir, JSONFile), append(b, '\n'), 0o644)
}

// ReadFiles reads a recorded summary. It is valid only if the JSON's hash matches its text and the
// text file holds the same bytes.
func ReadFiles(attemptDir string) (Summary, bool) {
	var s Summary
	raw, err := os.ReadFile(filepath.Join(attemptDir, JSONFile))
	if err != nil || json.Unmarshal(raw, &s) != nil || s.Text == "" {
		return Summary{}, false
	}
	sum := sha256.Sum256([]byte(s.Text))
	if hex.EncodeToString(sum[:]) != s.SHA256 {
		return Summary{}, false
	}
	txt, err := os.ReadFile(filepath.Join(attemptDir, TextFile))
	if err != nil || string(txt) != s.Text {
		return Summary{}, false
	}
	return s, true
}
