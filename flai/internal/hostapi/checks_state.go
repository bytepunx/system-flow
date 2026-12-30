package hostapi

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

func init() { registerWrites(fixedTable(checksStateSpecs)) }

// checksStateSpecs are the writes of the host-wide checks list that reaches
// no project (ADR-0341): moved into the projects it was written for, or
// removed, as flai serve checks move and clear --host-wide do. Each writes
// what the host keeps for every project, so like settings.check it needs the
// settings action on for every project (S-1040).
func checksStateSpecs() map[string]spec {
	return map[string]spec{
		// settings.checks_move: the host-wide list and timeout copied into the
		// own checks of each root to names, by its main checkout, then removed
		// from the host; with to empty, into the project the request arrives
		// through. flai refuses, exiting 1, a root that is not a system-flow
		// checkout and a host that holds no host-wide list: each is answered
		// as a rule, with its reason.
		"settings.checks_move": asRule(spec{action: ActionSettings, hostwide: true,
			describe: settingsDone("the host-wide checks moved into a project's own"), say: sayChecksMove, build: checksMove}),

		// settings.checks_clear: the host-wide list and timeout removed for
		// good, moved nowhere.
		"settings.checks_clear": {action: ActionSettings, hostwide: true,
			describe: settingsDone("the host-wide checks removed"), say: sayArgs(checksClear), build: checksClear},
	}
}

// checksMove builds flai serve checks move with one --to for each root the
// params name, or for the project the request arrives through when they
// name none; a root is an absolute path on one line.
func checksMove(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		To []string `json:"to"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	roots := in.To
	if len(roots) == 0 {
		if p.Root == "" {
			return nil, "", bad("name the main checkout of each project to move the host-wide checks into, in to")
		}
		roots = []string{p.Root}
	}
	args := []string{"serve", "checks", "move"}
	for _, root := range roots {
		if !filepath.IsAbs(root) || strings.ContainsFunc(root, unicode.IsControl) {
			return nil, "", bad("%q is not an absolute path on one line: name a project by its main checkout, such as /home/me/git/blog", root)
		}
		args = append(args, "--to="+root)
	}
	return args, "", nil
}

// sayChecksMove is settings.checks_move's journal line: the command, its
// roots named, or, with none named, the move into the request's project,
// which the journal entry names.
func sayChecksMove(raw json.RawMessage) string {
	if said := sayArgs(checksMove)(raw); said != "" {
		return said
	}
	return "flai serve checks move --to=<this project's main checkout>"
}

// checksClear builds flai serve checks clear --host-wide, which takes no
// params.
func checksClear(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	if _, e := decode[struct{}](raw); e != nil {
		return nil, "", e
	}
	return []string{"serve", "checks", "clear", "--host-wide"}, "", nil
}
