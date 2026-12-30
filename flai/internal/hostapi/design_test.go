package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/designsystem"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func init() {
	coverWrites(writeCover{
		table: designSpecs,
		good: map[string]goodCall{
			// S-1045: the design system started as flai design init starts it, committed for the dashboard
			"design.init": {`{"topics":[" ui ","flaiover"],` + rid + `}`, "design init --autocommit --trailer=" + Trailer + " --topics=ui --topics=flaiover --json", ""},
		},
		refused: map[string][]string{
			// S-1045: topics that are topic words, sub-projects the manifest lists (the harbour's lists none), no
			// other field, and a request ID
			"design.init": {`{"topics":["--json"],` + rid + `}`, `{"topics":["a,b"],` + rid + `}`, `{"topics":["two words"],` + rid + `}`, `{"topics":"ui",` + rid + `}`,
				`{"projects":["--trailer=x"],` + rid + `}`, `{"projects":["web"],` + rid + `}`, `{"force":true,` + rid + `}`, `["--force"]`, `{"topics":["ui"]}`},
		},
	})
}

// The token file and guidance where the harbour's manifest, with no design
// block, puts them.
const (
	tokenFile    = "design/system/design-system.tokens.json"
	guidanceFile = "design/system/design-system.md"
)

func writeFile(t *testing.T, root, rel string, data []byte) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDesignGetAnswersWhatDesignShowPrints(t *testing.T) {
	p := harbour(t)
	tokens, err := os.ReadFile("../designsystem/testdata/full.tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, p.Root, tokenFile, tokens)
	writeFile(t, p.Root, guidanceFile, []byte("---\ntitle: Design system\n---\n\n# Design system\n\n## Colour\n\ntext\n"))

	var got designsystem.Shown
	if err := call(t, p, "design.get", `{}`, &got); err != nil {
		t.Fatal(err)
	}
	if !got.Exists || got.Path != tokenFile || got.Guidance != guidanceFile || len(got.Problems) != 0 ||
		len(got.Themes) != 2 || got.Themes[0].Name != "light" || got.Themes[1].Name != "dark" ||
		!strings.Contains(got.CSS, "--color-primary") || !strings.Contains(got.Tailwind, "@theme") || len(got.Contrast) != 2 {
		t.Errorf("design.get = %+v, want the full token file shown in two themes with no problems", got)
	}
	if strings.Join(got.Headings, "|") != "Design system|Colour" {
		t.Errorf("headings = %q", got.Headings)
	}

	// exactly what flai design show --json prints: designsystem.Show's answer
	want, err := designsystem.Show(os.DirFS(p.Root), tokenFile, guidanceFile)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var raw json.RawMessage
	_ = call(t, p, "design.get", `{}`, &raw)
	if string(raw) != string(wantJSON) {
		t.Errorf("design.get differs from designsystem.Show:\n%s\nwant\n%s", raw, wantJSON)
	}
}

func TestDesignGetWithoutATokenFileSaysSo(t *testing.T) {
	p := harbour(t)
	var got designsystem.Shown
	if err := call(t, p, "design.get", `{}`, &got); err != nil {
		t.Fatalf("no token file is no error: %+v", err)
	}
	if got.Exists || got.Path != tokenFile || !strings.Contains(got.NoTokenFile, "no token file at "+tokenFile) ||
		!strings.Contains(got.NoTokenFile, "flai design init") || got.CSS != "" || len(got.Themes) != 0 {
		t.Errorf("design.get with no token file = %+v, want exists false and the message", got)
	}
	var raw map[string]any
	_ = call(t, p, "design.get", `{}`, &raw)
	if exists, ok := raw["exists"].(bool); !ok || exists {
		t.Errorf("exists = %v, want false on the wire", raw["exists"])
	}
}

func TestDesignGetListsATokenThatDoesNotParse(t *testing.T) {
	p := harbour(t)
	writeFile(t, p.Root, tokenFile, []byte(`{
  "color": {
    "$type": "color",
    "text": { "$value": { "colorSpace": "oklch", "components": [0.21, 0.02, 265] } },
    "link": { "$value": "{color.nowhere}" }
  }
}
`))
	var got designsystem.Shown
	if err := call(t, p, "design.get", `{}`, &got); err != nil {
		t.Fatalf("a token that does not parse is a problem, not an error: %+v", err)
	}
	if !got.Exists || len(got.Problems) == 0 {
		t.Fatalf("design.get = %+v, want the file's problems", got)
	}
	found := false
	for _, pr := range got.Problems {
		if pr.Path == "color.link" && pr.Line == 5 && strings.Contains(pr.Message, "color.nowhere") {
			found = true
		}
	}
	if !found {
		t.Errorf("problems = %+v, want color.link at line 5 naming color.nowhere", got.Problems)
	}
}

func TestDesignGetAnswersAnErrorWhenTheTokenFileCannotBeRead(t *testing.T) {
	p := harbour(t)
	if err := os.MkdirAll(filepath.Join(p.Root, filepath.FromSlash(tokenFile)), 0o755); err != nil {
		t.Fatal(err)
	}
	var got designsystem.Shown
	if err := call(t, p, "design.get", `{}`, &got); err == nil || err.Code != channel.CodeInternal {
		t.Errorf("design.get on a token file that is a folder = %+v, %+v; want an internal error", got, err)
	}
}

// worktree gives story a worktree as git links one, its manifest the
// harbour's, and answers its root.
func worktree(t *testing.T, p channel.Project, story string) string {
	t.Helper()
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	wt := repo.WorktreePath(story)
	manifest, err := os.ReadFile(filepath.Join(p.Root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, wt, ".git", []byte("gitdir: "+filepath.Join(p.Root, ".git", "worktrees", story)+"\n"))
	writeFile(t, wt, "system-flow.yaml", manifest)
	return wt
}

// S-0384: with a story, design.get reads the design system in its
// worktree, not the main checkout's; no params, or null, still read main's.
func TestDesignGetWithAStoryReadsItsWorktree(t *testing.T) {
	p := harbour(t)
	tokens, err := os.ReadFile("../designsystem/testdata/full.tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	wt := worktree(t, p, "S-0001")
	writeFile(t, wt, tokenFile, tokens)
	writeFile(t, wt, guidanceFile, []byte("# Design system\n\n## Proposed\n"))

	var got designsystem.Shown
	if err := call(t, p, "design.get", `{"story":"S-1"}`, &got); err != nil {
		t.Fatal(err)
	}
	if !got.Exists || got.Path != tokenFile || len(got.Themes) != 2 || strings.Join(got.Headings, "|") != "Design system|Proposed" {
		t.Errorf("design.get of S-0001 = %+v, want its worktree's token file and guidance", got)
	}
	for _, params := range []string{``, `null`, `{}`} {
		var main designsystem.Shown
		if err := call(t, p, "design.get", params, &main); err != nil {
			t.Fatalf("design.get with %q: %+v", params, err)
		}
		if main.Exists {
			t.Errorf("design.get with %q = %+v, want the main checkout's, which has no token file", params, main)
		}
	}
}

// S-0384: a story with no design system of its own to propose is refused,
// saying why, with no path on the host.
func TestDesignGetRefusesAStoryWithNothingToPropose(t *testing.T) {
	p := harbour(t)
	worktree(t, p, "S-0003")
	cases := []struct {
		name, params string
		code         int
		want         string
	}{
		{"an ID no item has", `{"story":"S-0099"}`, NotFound, "S-0099"},
		{"what is not an ID", `{"story":"../S-0001"}`, channel.CodeInvalidParams, "not an item ID"},
		{"a story that is not a string", `{"story":1}`, channel.CodeInvalidParams, "params"},
		{"a task", `{"story":"T-0001"}`, channel.CodeInvalidParams, "it is a task"},
		{"a done story", `{"story":"S-0003"}`, channel.CodeInvalidParams, "S-0003: it is done"},
		{"a story without a worktree", `{"story":"S-0002"}`, channel.CodeInvalidParams, "S-0002: it has no worktree at .flai-cache/worktrees/S-0002"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got designsystem.Shown
			err := call(t, p, "design.get", c.params, &got)
			if err == nil || err.Code != c.code || !strings.Contains(err.Message, c.want) {
				t.Fatalf("design.get %s = %+v, %+v; want code %d saying %q", c.params, got, err, c.code, c.want)
			}
			if strings.Contains(err.Message, p.Root) {
				t.Errorf("the refusal names a path on the host: %s", err.Message)
			}
		})
	}
}

// S-0384: a project with no story changing its design system proposes
// nothing, an empty list on the wire.
func TestDesignProposalsNoneIsAnEmptyList(t *testing.T) {
	p := harbour(t)
	worktree(t, p, "S-0001")
	var raw json.RawMessage
	if err := call(t, p, "design.proposals", `{}`, &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw) != "[]" {
		t.Errorf("design.proposals = %s, want []", raw)
	}
}

// initDesign calls design.init in p through run with params, as the host
// API's write table makes it.
func initDesign(t *testing.T, run Runner, p channel.Project, params string) (any, *channel.Error) {
	t.Helper()
	return methodsFrom(designSpecs(), run, time.Now, Host{})["design.init"](context.Background(), p, json.RawMessage(params))
}

// governing is the harbour with the sub-projects web and api in its manifest.
func governing(t *testing.T) channel.Project {
	t.Helper()
	p := harbour(t)
	path := filepath.Join(p.Root, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, "projects:\n  - name: web\n    path: apps/web\n    kind: sveltekit\n  - name: api\n    path: api\n    kind: go\n"...)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// S-1045: design.init runs flai design init in the project's folder,
// committing what it writes with the dashboard's trailer, each topic and
// sub-project one flag, and answers what flai printed.
func TestDesignInitRunsFlaiDesignInitAndAnswersWhatItWrote(t *testing.T) {
	p := governing(t)
	answer := `{"committed":true,"commit":"abc1234","guidance":"design/system/design-system.md","tokens":"design/system/design-system.tokens.json","topics":["ui","web"]}`
	rec := &recorder{ran: Ran{Stdout: []byte(answer)}}
	res, e := initDesign(t, rec.run, p, `{"topics":[" ui "],"projects":["web"],"request_id":"req-00000001"}`)
	if e != nil {
		t.Fatalf("design.init in a project with no design system: %+v", e)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("ran %d commands, want one", len(rec.runs))
	}
	want := "design init --autocommit --trailer=" + Trailer + " --topics=ui --project=web --json"
	if got := strings.Join(rec.runs[0].Args, " "); got != want || rec.runs[0].Dir != p.Root || rec.runs[0].Stdin != "" {
		t.Errorf("ran %q in %s, want %q in %s", got, rec.runs[0].Dir, want, p.Root)
	}
	if w, ok := res.(Written); !ok || string(w.Data) != answer {
		t.Errorf("answered %#v, want flai's answer %s", res, answer)
	}

	// with neither topics nor projects, flai's own default: all
	rec = &recorder{ran: Ran{Stdout: []byte(answer)}}
	if _, e := initDesign(t, rec.run, p, `{"request_id":"req-00000002"}`); e != nil {
		t.Fatal(e)
	}
	if got, want := strings.Join(rec.runs[0].Args, " "), "design init --autocommit --trailer="+Trailer+" --json"; got != want {
		t.Errorf("ran %q, want %q", got, want)
	}
}

// S-1045: a project whose token file or guidance is there has a design
// system, and design.init is Refused, saying which, with no command run and
// no command named for the operator to type.
func TestDesignInitIsRefusedWhenTheDesignSystemExists(t *testing.T) {
	for _, rel := range []string{tokenFile, guidanceFile} {
		t.Run(rel, func(t *testing.T) {
			p := harbour(t)
			writeFile(t, p.Root, rel, []byte("{}\n"))
			rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
			_, e := initDesign(t, rec.run, p, `{"request_id":"req-00000001"}`)
			if e == nil || e.Code != Refused || !strings.Contains(e.Message, rel) || !strings.Contains(e.Message, "design system already") {
				t.Fatalf("design.init with %s there = %+v, want Refused naming it", rel, e)
			}
			if strings.Contains(e.Message, "flai") || strings.Contains(e.Message, p.Root) {
				t.Errorf("the refusal names a command or a path on the host: %s", e.Message)
			}
			if len(rec.runs) != 0 {
				t.Errorf("ran %d commands, want none", len(rec.runs))
			}
		})
	}
}

// S-1045: flai design init's own exit 1, such as a design system that
// appeared between the check and the run or a stylesheet that could not be
// written, is answered as the failure it is, with flai's reason, not as a
// refusal: exit 1 is every error flai gives.
func TestDesignInitAnswersFlaisOwnExitOneAsAFailure(t *testing.T) {
	p := harbour(t)
	why := "the token file " + tokenFile + " is there already, so flai design init writes neither file"
	rec := &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": why}}}}
	_, e := initDesign(t, rec.run, p, `{"request_id":"req-00000001"}`)
	if e == nil || e.Code == Refused || !strings.Contains(e.Message, why) {
		t.Errorf("flai's exit 1 = %+v, want a failure that is not Refused, with %q", e, why)
	}
}

// S-1045: params that are not topic words or sub-projects of the manifest,
// a field design.init does not name, and a write without a request_id are
// refused before anything runs.
func TestDesignInitRefusesBadParams(t *testing.T) {
	p := governing(t)
	for _, params := range []string{
		`{"topics":["--json"],` + rid + `}`, `{"topics":["a,b"],` + rid + `}`, `{"topics":["two words"],` + rid + `}`, `{"topics":[""],` + rid + `}`,
		`{"topics":["-x"],` + rid + `}`, `{"topics":["a\n--autocommit"],` + rid + `}`, `{"topics":"ui",` + rid + `}`, `{"topics":[1],` + rid + `}`,
		`{"projects":["--trailer=x"],` + rid + `}`, `{"projects":["nope"],` + rid + `}`, `{"projects":["web,api"],` + rid + `}`, `{"projects":"web",` + rid + `}`,
		`{"stylesheet":"x.css",` + rid + `}`, `{"force":true,` + rid + `}`, `["--force"]`, `"--force"`, `{}`, `{"topics":["ui"]}`,
	} {
		rec := &recorder{}
		_, e := initDesign(t, rec.run, p, params)
		if e == nil || e.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
			t.Errorf("design.init %s: error %+v, ran %d command(s)", params, e, len(rec.runs))
		}
	}
	// a project whose manifest lists no sub-project takes none
	rec := &recorder{}
	if _, e := initDesign(t, rec.run, harbour(t), `{"projects":["web"],`+rid+`}`); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "lists none") {
		t.Errorf("a sub-project where the manifest lists none: %+v", e)
	}
}
