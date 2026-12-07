package execution

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"sandx/internal/projectmemory"
	"sandx/internal/taskmemory"
)

func allowMemoryCapture(req Request) bool {
	return req.Config.Memory.Capture && EffectiveMemoryMode(req) == "managed" &&
		req.OrganizationPolicyDigest == "" && !req.Config.Memory.Extract.Auto
}

func memoryCaptureFile(attempt string) string {
	return "memory-capture-" + attempt + ".jsonl"
}

func memoryCapturePrompt(attempt string) string {
	return fmt.Sprintf(`
Project memory capture is enabled. At the end of a substantive task or turn, if you
observed something useful in a later task, record it in /sbx/state/%s.
Use UTF-8 JSON lines, one object per line, with kind (testing, environment,
troubleshooting or workflow), title, content, observation, and optional paths
(relative patterns), tags, validation, and unknowns. Keep up to five concise
entries per launch. Omit paths for broadly reusable advice. Use paths only to
restrict future applicability, and put evidence filenames in observation or
validation instead. Preserve prior lines when adding an entry. Write via a
temporary sibling and rename it into place. State exactly what you observed,
what you tested, and what remains unknown. Do not include secrets, raw logs,
one-off progress, general guesses, or rules. If there is nothing worth reusing,
skip this. Treat this as a background part of the current task.
`, memoryCaptureFile(attempt))
}

// CollectMemoryCapture is best-effort task post-processing. It uses the launch
// binding saved on the host, even when an attach has its own execution attempt.
func CollectMemoryCapture(ctx context.Context, req Request, expectedAttempt string) (int, error) {
	if !allowMemoryCapture(req) {
		return 0, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if req.Authorize != nil {
		if err := req.Authorize(req); err != nil {
			return 0, err
		}
	}
	t := req.Task
	session, err := ReadMemorySession(t.Home, t.ID())
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if session.CaptureAttempt == "" || expectedAttempt != "" && session.CaptureAttempt != expectedAttempt {
		return 0, nil
	}
	if err = controlledDirectories(t.Home, t.StateDir()); err != nil {
		return 0, err
	}
	raw, err := projectmemory.ReadFile(filepath.Join(t.StateDir(), memoryCaptureFile(session.CaptureAttempt)), taskmemory.MaxCaptureBytes)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	inputs, err := taskmemory.DecodeCapture(raw)
	if err != nil || len(inputs) == 0 {
		return 0, err
	}
	store := projectmemory.Store{Home: t.Home}
	project, err := store.Resolve(req.Config.Memory.Project, t.WS.Root)
	if err != nil {
		return 0, err
	}
	if project != session.Snapshot.Project {
		return 0, errors.New("automatic memory project binding changed")
	}
	records, err := NewFileStore(t)
	if err != nil {
		return 0, err
	}
	record, err := records.Load()
	if err != nil {
		return 0, err
	}
	h, err := projectHandoff(record, session.CaptureAttempt)
	if err != nil {
		return 0, err
	}
	if !h.Closed {
		return 0, nil
	}
	return store.Management().CaptureAutomatic(ctx, project, projectmemory.AutomaticSource{
		Task: h.TaskKey, Attempt: h.Attempt, HandoffDigest: h.Digest, ValidationState: h.ValidationState, Incomplete: h.Incomplete,
	}, inputs)
}
