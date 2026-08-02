package awp

import (
	"os/exec"
	"strings"
)

type GitState struct {
	Branch string   `json:"branch"`
	Commit string   `json:"commit"`
	Dirty  bool     `json:"dirty"`
	Files  []string `json:"files"`
}

func ReadGit(root string) GitState {
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		b, err := cmd.Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(b))
	}
	state := GitState{Branch: run("branch", "--show-current"), Commit: run("rev-parse", "--verify", "HEAD")}
	status := run("status", "--porcelain", "--untracked-files=all")
	state.Dirty = status != ""
	for _, line := range strings.Split(status, "\n") {
		if len(line) >= 4 {
			state.Files = append(state.Files, strings.TrimSpace(line[3:]))
		}
	}
	return state
}
