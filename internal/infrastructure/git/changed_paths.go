package git

import (
	"fmt"
	"os/exec"
	"strings"
)

func ChangedPaths(root, base string) (map[string]bool, error) {
	command := exec.Command("git", "-C", root, "diff", "--relative", "--name-only", "-z", "--no-renames", "--end-of-options", base+"^{commit}", "--", ".")
	output, err := command.Output()
	if err != nil {
		if failure, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("git diff against %s: %w: %s", base, err, strings.TrimSpace(string(failure.Stderr)))
		}
		return nil, fmt.Errorf("git diff against %s: %w", base, err)
	}
	changed := map[string]bool{}
	for file := range strings.SplitSeq(string(output), "\x00") {
		if file != "" {
			changed[file] = true
		}
	}
	return changed, nil
}
