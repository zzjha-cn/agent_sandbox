package execution

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sandx/internal/config"
	"sandx/internal/projectmemory"
	"sandx/internal/taskmemory"
)

type captureDriver struct {
	testDriver
	submission string
}

func (d *captureDriver) Create(ctx context.Context, req Request) error {
	session, err := prepareMemoryContext(ctx, req, false)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(req.Task.StateDir(), memoryCaptureFile(session.CaptureAttempt)), []byte(d.submission), 0600)
}

func TestAutomaticMemoryLifecycle(t *testing.T) {
	ctx := context.Background()
	req, records := durableRequest(t)
	req.Config = config.Default()
	req.Config.DefaultAgent = "codex"
	req.Config.Memory = config.ProjectMemory{Mode: "managed", Project: "demo", Capture: true}
	store := projectmemory.Store{Home: req.Task.Home}
	if _, err := store.Create("demo"); err != nil {
		t.Fatal(err)
	}
	driver := &captureDriver{submission: `{"kind":"testing","title":"Prep watch","content":"Watching deps.lock changes the tag","observation":"Tag changed after watching deps.lock","unknowns":"Docker build and private network unverified"}`}
	driver.outcome = AgentOutcome{ExitCode: new(int), ContainerState: ContainerStopped}
	result, err := NewService(driver).WithStore(records).Run(ctx, req)
	if err != nil || result.State != Finished {
		t.Fatal(result, err)
	}
	p, err := store.Load("demo")
	if err != nil || len(p.History) != 1 {
		t.Fatal(p, err)
	}
	entry := p.History[0]
	if entry.Status != projectmemory.AutomaticActive || entry.Automatic.Task != req.Task.ID() || entry.Automatic.Attempt != result.AttemptID || entry.Automatic.HandoffDigest == "" || entry.Reviewer != "" {
		t.Fatalf("wrong source or state: %+v", entry)
	}
	prompt, err := os.ReadFile(filepath.Join(req.Task.GenDir(), "memory-prompt.txt"))
	if err != nil || !strings.Contains(string(prompt), memoryCaptureFile(result.AttemptID)) {
		t.Fatal("capture endpoint absent from runner prompt", err)
	}
	count, err := CollectMemoryCapture(ctx, req, result.AttemptID)
	p2, _ := store.Load("demo")
	if err != nil || count != 0 || p.Sequence != p2.Sequence {
		t.Fatal("replay changed project history", count, err)
	}
	req.MemoryAttemptID = "attach"
	attached, err := prepareMemory(req, true)
	if err != nil || attached.CaptureAttempt != result.AttemptID || len(attached.Snapshot.Entries) != 0 {
		t.Fatal("attach changed the active launch or its snapshot", attached, err)
	}
	approved, err := store.Select("demo", projectmemory.Selection{})
	if err != nil || len(approved.Entries) != 0 {
		t.Fatal("automatic memory escaped its policy", approved.Entries, err)
	}
	req.Fresh, req.MemoryAttemptID = true, "next"
	session, err := prepareMemory(req, false)
	if err != nil || len(session.Snapshot.Entries) != 1 || session.Snapshot.Entries[0].Digest != entry.Digest ||
		!strings.Contains(session.Snapshot.Context, "Docker build and private network unverified") {
		t.Fatal("fresh run did not receive bounded observation", session, err)
	}
	managed := req
	managed.Config.Memory.Capture = false
	managed.Config.Memory.Snapshot = session.Snapshot.Digest
	managed.OrganizationPolicyDigest = "policy"
	if err = validateMemory(managed); err == nil {
		t.Fatal("organization accepted a personal automatic snapshot")
	}
	edited, err := store.Management().EditAutomatic(ctx, "demo", entry.ID, entry.Digest, "Prep tag", "Corrected scope", nil)
	if err != nil || edited.Revision != entry.Revision+1 || edited.Experience != nil {
		t.Fatal(edited, err)
	}
	if err = store.Check(*session.Snapshot); err == nil {
		t.Fatal("edited snapshot was still accepted")
	}
	corrected, err := store.Select("demo", projectmemory.Selection{Automatic: true})
	if err != nil || len(corrected.Entries) != 1 || corrected.Entries[0].Digest != edited.Digest ||
		strings.Contains(corrected.Context, "Watching deps.lock changes the tag") {
		t.Fatal("search did not pick up the correction", corrected, err)
	}
	if _, err = store.Review("demo", edited.ID, edited.Digest, "archived", "operator", "obsolete"); err != nil {
		t.Fatal(err)
	}
	// Simulate collection from a delayed copy of the first submission.
	original, err := taskmemory.DecodeCapture([]byte(driver.submission))
	if err != nil {
		t.Fatal(err)
	}
	count, err = store.Management().CaptureAutomatic(ctx, "demo", *entry.Automatic, original)
	if err != nil || count != 0 {
		t.Fatal("archived memory reappeared", count, err)
	}
	req.MemoryAttemptID = "last"
	session, err = prepareMemory(req, false)
	if err != nil || len(session.Snapshot.Entries) != 0 {
		t.Fatal("forgotten observation leaked into next run", session, err)
	}
}

func TestInvalidCaptureDoesNotFailTask(t *testing.T) {
	req, records := durableRequest(t)
	req.Config = config.Default()
	req.Config.DefaultAgent = "codex"
	req.Config.Memory = config.ProjectMemory{Mode: "managed", Project: "demo", Capture: true}
	store := projectmemory.Store{Home: req.Task.Home}
	if _, err := store.Create("demo"); err != nil {
		t.Fatal(err)
	}
	driver := &captureDriver{submission: `{"kind":"testing","title":"Fake","content":"Fake","observation":"Fake","status":"approved"}`}
	driver.outcome = AgentOutcome{ExitCode: new(int), ContainerState: ContainerStopped}
	result, err := NewService(driver).WithStore(records).Run(context.Background(), req)
	if err != nil || result.State != Finished {
		t.Fatal(result, err)
	}
	p, err := store.Load("demo")
	if err != nil || len(p.History) != 0 {
		t.Fatal(p, err)
	}
}
