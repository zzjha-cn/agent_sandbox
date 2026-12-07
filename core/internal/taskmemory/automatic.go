package taskmemory

import (
	"bufio"
	"bytes"
	"errors"
	"strings"

	"sandx/internal/projectmemory"
)

const MaxCaptureBytes = 24 << 10

// Use one observation per line so a conversational session can submit more
// than once. The host owns ID, source, status and applicability facts.
func DecodeCapture(data []byte) ([]projectmemory.Input, error) {
	if len(data) > MaxCaptureBytes {
		return nil, errors.New("automatic memory exceeds 24 KiB")
	}
	var inputs []projectmemory.Input
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		line := bytes.TrimSpace(lines.Bytes())
		if len(line) == 0 {
			continue
		}
		var v struct {
			Kind        string   `json:"kind"`
			Title       string   `json:"title"`
			Content     string   `json:"content"`
			Paths       []string `json:"paths,omitempty"`
			Tags        []string `json:"tags,omitempty"`
			Observation string   `json:"observation"`
			Validation  string   `json:"validation,omitempty"`
			Unknowns    string   `json:"unknowns,omitempty"`
		}
		if len(inputs) >= projectmemory.MaxAutomaticPerAttempt || decode(line, &v) != nil {
			return nil, errors.New("invalid automatic memory submission")
		}
		// Check decoded strings as JSON escaping can hide obvious credential patterns.
		for _, field := range append([]string{v.Title, v.Content, v.Observation, v.Validation, v.Unknowns}, append(v.Paths, v.Tags...)...) {
			if err := checkSafe([]byte(field)); err != nil {
				return nil, err
			}
		}
		if strings.TrimSpace(v.Validation) == "" && strings.TrimSpace(v.Unknowns) == "" {
			v.Unknowns = "No separate verification reported."
		}
		inputs = append(inputs, projectmemory.Input{Kind: v.Kind, Title: v.Title, Content: v.Content, Paths: v.Paths, Tags: v.Tags,
			Experience: &projectmemory.Experience{Observations: v.Observation, Validation: v.Validation, Unknowns: v.Unknowns}})
	}
	return inputs, lines.Err()
}
