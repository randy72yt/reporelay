package awp

import (
	"fmt"
	"strings"
)

func (p *Project) Context(taskID, provider string, full bool) (string, error) {
	_, _, status, tasks, err := p.LoadCore()
	if err != nil {
		return "", err
	}
	if taskID == "" && status.ActiveTask != nil {
		taskID = *status.ActiveTask
	}
	git := ReadGit(p.Root)
	var b strings.Builder
	fmt.Fprintln(&b, "# RepoRelay Context")
	if provider != "" {
		fmt.Fprintf(&b, "Provider: %s\n", provider)
	}
	fmt.Fprintf(&b, "Phase: %s\nSummary: %s\n", status.Phase, status.Summary)
	if status.ActiveSession != nil {
		fmt.Fprintf(&b, "Active session: %s\n", *status.ActiveSession)
	} else {
		fmt.Fprintln(&b, "Active session: none")
	}
	if taskID != "" {
		task, err := FindTask(&tasks, taskID)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\n## Task %s: %s\nStatus: %s\nRecommended role: %s\nObjective: %s\n", task.ID, task.Title, task.Status, task.Role, task.Objective)
		if full {
			fmt.Fprintln(&b, "Acceptance:")
			for _, a := range task.Acceptance {
				fmt.Fprintln(&b, "- "+a)
			}
		}
	} else {
		fmt.Fprintln(&b, "Active task: none")
	}
	if len(status.Blockers) > 0 {
		fmt.Fprintln(&b, "\n## Blockers")
		for _, x := range status.Blockers {
			fmt.Fprintln(&b, "- "+x)
		}
	}
	if len(status.NextActions) > 0 {
		fmt.Fprintln(&b, "\n## Next Actions")
		for _, x := range status.NextActions {
			fmt.Fprintln(&b, "- "+x)
		}
	}
	if len(status.References.Decisions)+len(status.References.Files) > 0 {
		fmt.Fprintln(&b, "\n## References")
		for _, x := range status.References.Decisions {
			fmt.Fprintln(&b, "- decision: "+x)
		}
		for _, x := range status.References.Files {
			fmt.Fprintln(&b, "- file: "+x)
		}
	}
	fmt.Fprintln(&b, "\n## Git")
	fmt.Fprintf(&b, "Branch: %s\nCommit: %s\nDirty: %t\n", valueOr(git.Branch, "unavailable"), valueOr(git.Commit, "unavailable"), git.Dirty)
	if git.Dirty {
		for _, f := range git.Files {
			fmt.Fprintln(&b, "- "+f)
		}
	}
	if status.LatestSession != nil {
		fmt.Fprintf(&b, "\nLatest handoff: .ai/history/sessions/%s.yaml and .ai/HANDOFF.md\n", *status.LatestSession)
	}
	return b.String(), nil
}

func valueOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
