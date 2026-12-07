package projectmemory

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

const AutomaticActive = "automatic"
const MaxAutomaticPerAttempt = 5

// AutomaticSource is a host record of where an agent reported an experience.
// A handoff digest binds execution facts, not the truth of the agent's text.
type AutomaticSource struct {
	Task            string `json:"task_key"`
	Attempt         string `json:"attempt_id"`
	HandoffDigest   string `json:"handoff_digest"`
	ValidationState string `json:"validation_state"`
	Incomplete      bool   `json:"incomplete"`
}

func (a AutomaticSource) Validate() error {
	sum, prefixed := strings.CutPrefix(a.HandoffDigest, "sha256:")
	_, err := hex.DecodeString(sum)
	if a.Task == "" || len(a.Task) > 512 || !ValidID(a.Attempt) || !prefixed || len(sum) != 64 || err != nil {
		return errors.New("invalid automatic memory source")
	}
	return nil
}

func (e Entry) usable(automatic bool) bool {
	return e.Status == "approved" || automatic && e.Status == AutomaticActive && e.Automatic != nil
}

// CaptureAutomatic appends observations atomically. Historical keys also
// suppress replay after correction or archival.
func (s *ManagementService) CaptureAutomatic(ctx context.Context, project string, source AutomaticSource, inputs []Input) (int, error) {
	if s.actor != nil || len(inputs) > MaxAutomaticPerAttempt || source.Validate() != nil {
		return 0, errors.New("invalid personal automatic memory capture")
	}
	for i := range inputs {
		in := &inputs[i]
		in.Source = "agent:codex"
		if in.Kind == "constraint" || in.Supersedes != "" || len(in.Requires) != 0 || in.Experience == nil || strings.TrimSpace(in.Experience.Observations) == "" {
			return 0, errors.New("automatic memory requires a reusable observation")
		}
		if err := in.Validate(); err != nil {
			return 0, err
		}
	}
	if len(inputs) == 0 {
		return 0, nil
	}
	count := 0
	err := s.repository.UpdateProject(ctx, project, 0, func(p *Project) error {
		titles, contents := map[string]bool{}, map[string]bool{}
		used := 0
		for _, old := range p.History {
			titles[old.Kind+"\x00"+normalized(old.Title)] = true
			contents[old.Kind+"\x00"+normalized(old.Content)] = true
			if old.Revision == 1 && old.Automatic != nil && old.Automatic.Task == source.Task && old.Automatic.Attempt == source.Attempt {
				used++
			}
		}
		for _, in := range inputs {
			title, content := in.Kind+"\x00"+normalized(in.Title), in.Kind+"\x00"+normalized(in.Content)
			if titles[title] || contents[content] || used+count >= MaxAutomaticPerAttempt {
				continue
			}
			entry := Entry{Input: in, Automatic: &source, ID: ID(), Revision: 1, Status: AutomaticActive, CreatedAt: time.Now().UTC()}
			entry.Digest = entryDigest(entry)
			p.History = append(p.History, entry)
			titles[title], contents[content] = true, true
			count++
		}
		if count == 0 {
			return errUnchangedAutomatic
		}
		return nil
	})
	if errors.Is(err, errUnchangedAutomatic) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return count, nil
}

var errUnchangedAutomatic = errors.New("no new automatic memory")

// EditAutomatic preserves task provenance and appends a user correction. A
// stale digest cannot overwrite a concurrent edit or archival.
func (s *ManagementService) EditAutomatic(ctx context.Context, project, id, digest, title, content string, paths []string) (Entry, error) {
	if s.actor != nil || digest == "" {
		return Entry{}, errors.New("editing personal automatic memory requires its current digest")
	}
	var edited Entry
	err := s.repository.UpdateProject(ctx, project, 0, func(p *Project) error {
		for _, e := range p.Latest() {
			if e.ID == id && e.Digest == digest && e.Status == AutomaticActive {
				edited = e
				break
			}
		}
		if edited.ID == "" {
			return errors.New("automatic memory absent, archived or changed")
		}
		edited.Content = content
		// Keep the original report in history. Its claims need not support the
		// corrected text and should not be injected alongside it.
		edited.Experience = nil
		if title != "" {
			edited.Title = title
		}
		if paths != nil {
			edited.Paths = paths
		}
		if err := edited.Input.Validate(); err != nil {
			return err
		}
		now := time.Now().UTC()
		edited.Revision++
		edited.Reviewer, edited.Reason, edited.ReviewedAt = "operator", "corrected automatic memory", &now
		edited.Digest = entryDigest(edited)
		p.History = append(p.History, edited)
		return nil
	})
	return edited, err
}
