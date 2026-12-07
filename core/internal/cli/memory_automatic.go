package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"sandx/internal/execution"
	"sandx/internal/governance"
	"sandx/internal/projectmemory"
	"sandx/internal/task"
)

func (a *App) collectTaskMemory(t task.Task) {
	if !a.Cfg.Memory.Capture {
		return
	}
	org, err := governance.Load()
	if err != nil || org.Managed {
		return
	}
	count, err := execution.CollectMemoryCapture(context.Background(), execution.Request{Task: t, Config: a.Cfg}, "")
	if err != nil {
		fmt.Fprintf(a.Err, "sbx: project memory capture: %v\n", err)
	} else if count > 0 {
		fmt.Fprintf(a.Err, "sbx: saved %d project memory entries\n", count)
	}
}

func (a *App) addAutomaticMemoryCommands(root *cobra.Command) {
	for _, action := range []string{"edit", "forget"} {
		var project, title, content string
		var paths []string
		short := "Correct an automatically captured project memory"
		if action == "forget" {
			short = "Stop using an automatically captured project memory"
		}
		command := &cobra.Command{Use: action + " <entry>", Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.memoryStore(true)
			if err != nil {
				return err
			}
			p, err := s.Load(project)
			if err != nil {
				return err
			}
			for _, current := range p.Latest() {
				if current.ID != args[0] || current.Status != projectmemory.AutomaticActive {
					continue
				}
				var saved projectmemory.Entry
				if action == "edit" {
					if cmd.Flags().Changed("paths") && paths == nil {
						paths = []string{}
					}
					saved, err = s.Management().EditAutomatic(cmd.Context(), project, current.ID, current.Digest, title, content, paths)
				} else {
					saved, err = s.Management().Review(cmd.Context(), project, current.ID, current.Digest, "archived", "operator", "stopped using automatic memory", 0, nil)
				}
				if err != nil {
					return err
				}
				return json.NewEncoder(a.Out).Encode(saved)
			}
			return errors.New("active automatic memory not found")
		}}
		command.Flags().StringVar(&project, "project", "", "registered project")
		_ = command.MarkFlagRequired("project")
		if action == "edit" {
			command.Flags().StringVar(&title, "title", "", "replacement title")
			command.Flags().StringVar(&content, "content", "", "corrected memory text, including any limits")
			command.Flags().StringSliceVar(&paths, "paths", nil, "replace relative path patterns; use an empty value for project-wide memory")
			_ = command.MarkFlagRequired("content")
		}
		root.AddCommand(command)
	}
}
