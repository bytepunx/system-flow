package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/designsystem"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/topics"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func designMethods() map[string]channel.Method {
	return map[string]channel.Method{
		// design.get: as flai design show --json; the project's design system,
		// its tokens per theme, their problems, renderings, and contrast. No
		// token file is no error but an answer that says so. With a story,
		// as flai design show --story: the design system in that open
		// story's worktree (S-0384).
		"design.get": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			in, e := decode[struct {
				Story string `json:"story"`
			}](raw)
			if e != nil {
				return nil, e
			}
			if in.Story != "" {
				return storyDesign(ctx, p, in.Story)
			}
			done := perf.Track(ctx, "manifest.load")
			m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
			done()
			if err != nil {
				return nil, failed(err)
			}
			defer perf.Track(ctx, "design.read")()
			shown, err := designsystem.Show(os.DirFS(p.Root), m.DesignTokens(), m.DesignGuidance())
			if err != nil {
				return nil, failed(err)
			}
			shown.Stylesheet = m.DesignStylesheet()
			return shown, nil
		},
		// design.proposals: as flai design proposals --json; the open
		// stories whose branches, or whose worktrees uncommitted, change the
		// design system, each with its ID, title, state, and the paths it
		// changes; none is [] (S-0384).
		"design.proposals": func(ctx context.Context, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
			done := perf.Track(ctx, "repo.open")
			repo, err := workitem.Open(p.Root)
			done()
			if err != nil {
				return nil, failed(err)
			}
			r := execx.Timed(ctx, execx.System{})
			repo.Git = r
			defer perf.Track(ctx, "design.proposals")()
			out, err := designsystem.Proposals(r, repo)
			if err != nil {
				return nil, failed(err)
			}
			return out, nil
		},
	}
}

func init() { registerWrites(fixedTable(designSpecs)) }

// designSpecs are the design system's writes (S-1045). design.init starts the
// design system as flai design init does: the starter token file and
// guidance, and the design stylesheet when the manifest names one, committed
// on the main branch as the dashboard's other writes are. It needs no host
// action, as adr.new and file.save, which also commit on the main branch, do
// not (S-1030's inventory, row C39). A project that has a design system,
// its token file or its guidance, is refused before anything runs; flai's
// own exit 1, which is every error it gives, is the failure it says.
func designSpecs() map[string]spec {
	return map[string]spec{
		"design.init": {build: designInit},
	}
}

// designInit is design.init's command line: flai design init, committing
// what it writes, with each topic as --topics and each sub-project as
// --project. Every value becomes a flag's value, so each is one topic word,
// which no dash or comma begins or splits, and each sub-project one the
// manifest lists. A project whose token file or guidance is there is
// Refused, saying which, with nothing run.
func designInit(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := strictParams[struct {
		Topics    []string `json:"topics"`
		Projects  []string `json:"projects"`
		RequestID string   `json:"request_id"`
	}](raw, `give topics, the guidance's topics, and projects, the sub-projects the design system governs, both optional, such as {"projects":["web"]}`)
	if e != nil {
		return nil, "", e
	}
	m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
	if err != nil {
		return nil, "", failed(err)
	}
	args := []string{"design", "init", "--autocommit", "--trailer=" + Trailer}
	for _, t := range in.Topics {
		t = strings.TrimSpace(t)
		if !topics.Valid(t) {
			return nil, "", bad("topic %q is not a topic: one word of letters, digits, dot, dash, or underscore, beginning with a letter or digit", t)
		}
		args = append(args, "--topics="+t)
	}
	known := make([]string, 0, len(m.Projects))
	for _, sp := range m.Projects {
		known = append(known, sp.Name)
	}
	for _, name := range in.Projects {
		name = strings.TrimSpace(name)
		if !slices.Contains(known, name) || !topics.Valid(name) {
			if len(known) == 0 {
				return nil, "", bad("%q is not a sub-project of this project, whose manifest lists none: leave projects out and name the topics", name)
			}
			return nil, "", bad("%q is not a sub-project of this project: its manifest lists %s", name, strings.Join(known, ", "))
		}
		args = append(args, "--project="+name)
	}
	for _, f := range []struct{ what, path string }{{"token file", m.DesignTokens()}, {"guidance", m.DesignGuidance()}} {
		_, err := os.Stat(filepath.Join(p.Root, filepath.FromSlash(f.path)))
		switch {
		case err == nil:
			return nil, "", &channel.Error{Code: Refused, Message: "this project has a design system already: its " + f.what + " " + f.path +
				" is there, so nothing was written; the design page shows it"}
		case !errors.Is(err, fs.ErrNotExist):
			return nil, "", failed(fmt.Errorf("look for the design system's %s %s: %w", f.what, f.path, err))
		}
	}
	return args, "", nil
}

// storyDesign is the design system in the worktree of the open story id
// names. An ID no item has is NotFound; an item that is not a story, a
// story done or cancelled, and a story without a worktree are refused; a
// worktree that cannot be read fails.
func storyDesign(ctx context.Context, p channel.Project, id string) (any, *channel.Error) {
	if e := needID(id); e != nil {
		return nil, e
	}
	done := perf.Track(ctx, "repo.open")
	repo, err := workitem.Open(p.Root)
	done()
	if err != nil {
		return nil, failed(err)
	}
	defer perf.Track(ctx, "design.read")()
	shown, _, err := designsystem.ShowStory(repo, id)
	var refused *designsystem.Refused
	switch {
	case errors.Is(err, workitem.ErrNotFound):
		return nil, &channel.Error{Code: NotFound, Message: inRepo(p.Root, err)}
	case errors.As(err, &refused):
		return nil, bad("%s", inRepo(p.Root, err))
	case err != nil:
		return nil, failed(err)
	}
	return shown, nil
}

// inRepo is err's message with the project's root left out of the paths it
// names, which an answer gives relative to the repository.
func inRepo(root string, err error) string {
	return strings.ReplaceAll(err.Error(), filepath.Clean(root)+string(filepath.Separator), "")
}
