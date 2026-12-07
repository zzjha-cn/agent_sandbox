package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"sandx/internal/execution"
	"sandx/internal/governance"
	"sandx/internal/projectmemory"
	"sandx/internal/task"
	"sandx/internal/workspace"
)

// Local memory commands never require Docker or a Git working directory.
func (a *App) memoryStore(mutate bool) (projectmemory.Store, error) {
	if a.Home == "" {
		if e := a.setHome(); e != nil {
			return projectmemory.Store{}, e
		}
	}
	org, e := governance.Load()
	if e != nil {
		return projectmemory.Store{}, e
	}
	return org.MemoryStore(a.Home, os.Getuid(), mutate)
}
func (a *App) addProjectMemoryCommands(root *cobra.Command) {
	project := &cobra.Command{Use: "project", Short: "Register and bind local project knowledge"}
	project.AddCommand(&cobra.Command{Use: "create <project>", Short: "Create an empty local project memory store", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		s, e := a.memoryStore(true)
		if e != nil {
			return e
		}
		v, e := s.Create(args[0])
		if e != nil {
			return e
		}
		return json.NewEncoder(a.Out).Encode(v)
	}})
	var bindProject, repo string
	bind := &cobra.Command{Use: "bind", Short: "Bind a Git repository and all its worktrees to one project", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		s, e := a.memoryStore(true)
		if e != nil {
			return e
		}
		ws, e := workspace.Resolve(repo)
		if e != nil {
			return e
		}
		return s.Bind(bindProject, ws.Root)
	}}
	bind.Flags().StringVar(&bindProject, "project", "", "registered project")
	bind.Flags().StringVar(&repo, "repo", ".", "Git repository or worktree directory")
	_ = bind.MarkFlagRequired("project")
	project.AddCommand(bind)
	project.AddCommand(&cobra.Command{Use: "show <project>", Short: "Print project metadata and immutable review history as JSON", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		s, e := a.memoryStore(false)
		if e != nil {
			return e
		}
		v, e := s.Load(args[0])
		if e != nil {
			return e
		}
		return json.NewEncoder(a.Out).Encode(v)
	}})
	root.AddCommand(project)
	var snapProject string
	var snapPaths, snapTags []string
	var snapQuery, snapRepo string
	var snapFacts map[string]string
	var snapWatch []string
	var snapLimit, snapBytes int
	snapshot := &cobra.Command{Use: "snapshot", Short: "Freeze approved project knowledge and print a reusable snapshot (JSON)", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		s, e := a.memoryStore(true)
		if e != nil {
			return e
		}
		if _, e = s.Load(snapProject); e != nil {
			return e
		}
		observation, e := (projectmemory.FileObservationProvider{Root: snapRepo, Watch: snapWatch, Facts: snapFacts}).Observe(cmd.Context())
		facts := observation.Values
		if e != nil {
			return e
		}
		v, e := s.Queries().Search(cmd.Context(), snapProject, projectmemory.Selection{Paths: snapPaths, Tags: snapTags, Query: snapQuery, Facts: facts, Limit: snapLimit, Bytes: snapBytes})
		if e != nil {
			return e
		}
		if e = s.Pin(v); e != nil {
			return e
		}
		return json.NewEncoder(a.Out).Encode(v)
	}}
	snapshot.Flags().StringVar(&snapProject, "project", "", "registered project")
	snapshot.Flags().StringSliceVar(&snapPaths, "paths", nil, "relative affected paths")
	snapshot.Flags().StringSliceVar(&snapTags, "tags", nil, "matching tags")
	snapshot.Flags().StringVar(&snapQuery, "query", "", "bounded lexical query; empty preserves stable ID order")
	snapshot.Flags().StringToStringVar(&snapFacts, "facts", nil, "operator-observed equality facts, key=value; never credentials")
	snapshot.Flags().StringSliceVar(&snapWatch, "watch", nil, "explicit relative input files to hash (max 16)")
	snapshot.Flags().StringVar(&snapRepo, "repo", ".", "root for explicit watch files")
	snapshot.Flags().IntVar(&snapLimit, "limit", 0, "entry budget, 1-20 (zero uses 20)")
	snapshot.Flags().IntVar(&snapBytes, "max-bytes", 0, "context byte budget, 256-16384 (zero uses 16384)")
	_ = snapshot.MarkFlagRequired("project")
	root.AddCommand(snapshot)
	a.addMemoryRetrievalCommands(root)
	a.addAutomaticMemoryCommands(root)
	var addProject, file string
	add := &cobra.Command{Use: "add", Short: "Submit a manual experience candidate (never automatically approved)", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		s, e := a.memoryStore(true)
		if e != nil {
			return e
		}
		b, e := projectmemory.ReadFile(file, projectmemory.MaxBytes)
		if e != nil {
			return e
		}
		v, e := projectmemory.DecodeInput(bytes.NewReader(b))
		if e != nil {
			return e
		}
		entry, e := s.Management().SubmitCandidate(cmd.Context(), addProject, v, 0)
		if e != nil {
			return e
		}
		return json.NewEncoder(a.Out).Encode(entry)
	}}
	add.Flags().StringVar(&addProject, "project", "", "registered project")
	add.Flags().StringVar(&file, "file", "", "JSON with kind/title/content/source and optional paths/tags/supersedes")
	_ = add.MarkFlagRequired("project")
	_ = add.MarkFlagRequired("file")
	root.AddCommand(add)
	for _, name := range []string{"list", "candidates", "show"} {
		name := name
		var project string
		c := &cobra.Command{Use: name, Short: "Read project memory entries as JSON", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
			s, e := a.memoryStore(false)
			if e != nil {
				return e
			}
			p, e := s.Load(project)
			if e != nil {
				return e
			}
			if name == "show" {
				for _, entry := range p.Latest() {
					if entry.ID == args[0] {
						return json.NewEncoder(a.Out).Encode(entry)
					}
				}
				return errors.New("memory entry not found")
			}
			entries := []projectmemory.Entry{}
			for _, entry := range p.Latest() {
				if name != "candidates" || entry.Status == "candidate" {
					entries = append(entries, entry)
				}
			}
			return json.NewEncoder(a.Out).Encode(entries)
		}}
		if name == "show" {
			c.Use = "show <entry>"
			c.Args = cobra.ExactArgs(1)
		}
		c.Flags().StringVar(&project, "project", "", "registered project")
		_ = c.MarkFlagRequired("project")
		root.AddCommand(c)
	}
	for name, status := range map[string]string{"approve": "approved", "reject": "rejected", "archive": "archived", "renew": "renewed"} {
		name, status := name, status
		var project, digest, reviewer, reason, reviewDue string
		var sequence uint64
		c := &cobra.Command{Use: name + " <entry>", Short: "Record an explicit review bound to the displayed entry digest", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			s, e := a.memoryStore(true)
			if e != nil {
				return e
			}
			var due *time.Time
			if reviewDue != "" {
				parsed, err := time.Parse(time.RFC3339, reviewDue)
				if err != nil {
					return err
				}
				due = &parsed
			}
			if s.Actor != nil && sequence == 0 {
				return errors.New("organization review requires --sequence from project show")
			}
			entry, e := s.Management().Review(cmd.Context(), project, args[0], digest, status, reviewer, reason, sequence, due)
			if e != nil {
				return e
			}
			return json.NewEncoder(a.Out).Encode(entry)
		}}
		c.Flags().StringVar(&project, "project", "", "registered project")
		c.Flags().StringVar(&digest, "digest", "", "current entry digest from show/candidates")
		c.Flags().StringVar(&reviewer, "reviewer", "", "personal review declaration; organization identity comes from the host UID")
		c.Flags().StringVar(&reviewDue, "review-due", "", "future RFC3339 expiry for approval/renewal")
		c.Flags().Uint64Var(&sequence, "sequence", 0, "expected project sequence (required for organization reviews)")
		c.Flags().StringVar(&reason, "reason", "", "review explanation")
		for _, f := range []string{"project", "digest", "reason"} {
			_ = c.MarkFlagRequired(f)
		}
		root.AddCommand(c)
	}
	var scope, attempt string
	var recalls bool
	status := &cobra.Command{Use: "status <task>", Short: "Read the recorded memory mode and snapshot without Docker (JSON)", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if _, e := a.memoryStore(false); e != nil {
			return e
		}
		var t task.Task
		var e error
		switch scope {
		case "general":
			t, e = task.NewExecution(a.Home, args[0])
		case "git":
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			ws, err := workspace.Resolve(cwd)
			if err != nil {
				return err
			}
			t, e = task.New(a.Home, ws, args[0])
		default:
			return errors.New("--scope must be git or general")
		}
		if e != nil {
			return e
		}
		if attempt == "" {
			v, e := execution.ReadMemorySession(a.Home, t.ID())
			if e != nil {
				return e
			}
			if recalls {
				if v.RecallID == "" {
					return errors.New("session has no runtime recall ledger")
				}
				history, err := execution.ReadMemoryRecalls(a.Home, t.ID(), v.RecallID)
				if err != nil {
					return err
				}
				return json.NewEncoder(a.Out).Encode(history)
			}
			return json.NewEncoder(a.Out).Encode(v)
		}
		if recalls {
			return errors.New("--recalls requires the current session; omit --attempt")
		}
		if !projectmemory.ValidID(attempt) {
			return errors.New("invalid attempt ID")
		}
		b, e := projectmemory.ReadFile(filepath.Join(execution.MemoryTaskDir(a.Home, t.ID()), attempt+".json"), 1<<20)
		if e != nil {
			return e
		}
		_, e = fmt.Fprintln(a.Out, string(b))
		return e
	}}
	status.Flags().BoolVar(&recalls, "recalls", false, "read current session runtime recall records without Docker (JSON)")
	status.Flags().StringVar(&scope, "scope", "git", "task namespace: git or general")
	status.Flags().StringVar(&attempt, "attempt", "", "specific recorded attempt ID (default: current session)")
	root.AddCommand(status)
}
