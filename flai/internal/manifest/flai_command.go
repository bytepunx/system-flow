package manifest

import (
	"fmt"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

// FlaiCommand is the flai.command the manifest at path names, or "" when it
// names none, read without Load's other rules: Load refuses a manifest whose
// flai.minimum is above the running flai, and a flai behind a branch must
// still learn which program runs the branch's own (ADR-0201). A path Load
// refuses is refused here too, naming the key, so that nothing runs from it.
func FlaiCommand(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var m struct {
		Flai struct {
			Command string `yaml:"command"`
		} `yaml:"flai"`
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return "", fmt.Errorf("parse %s: %w", path, err)
	}
	command := strings.TrimSpace(m.Flai.Command)
	if r := flaiCommandProblem(command); r != "" {
		return "", fmt.Errorf("%s: flai.command %q %s", path, command, r)
	}
	return command, nil
}

// flaiCommandProblem says what is wrong with flai.command, or "" when it is
// valid or empty.
func flaiCommandProblem(command string) string {
	return repoPathProblem(strings.TrimSpace(command), "a program", "scripts/flai.sh", "scripts/flai.sh")
}
