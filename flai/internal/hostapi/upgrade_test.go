package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/channel/channeltest"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/template"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

func init() {
	coverWrites(writeCover{
		table: func() map[string]spec { return upgradeSpecs(systemGit) },
		good: map[string]goodCall{
			// S-1019, ADR-0398 §8: the template upgrade session, its reads answered in flai serve's process, its
			// writes the flai upgrade commands under the template-upgrade host action
			"upgrade.status":  {`{}`, "", ""},
			"upgrade.file":    {`{"path":"CLAUDE.md"}`, "", ""},
			"upgrade.start":   {`{"ref":"1.2.0","vars":["team=billing","motto=--not a flag"],` + rid + `}`, "upgrade start --ref=1.2.0 --var=team=billing --var=motto=--not a flag --json", ""},
			"upgrade.approve": {`{"paths":["CLAUDE.md","design/conventions/./git.md"],` + rid + `}`, "upgrade approve --json -- CLAUDE.md design/conventions/git.md", ""},
			"upgrade.finish":  {`{"trailers":["Co-Authored-By: Olive <olive@example.test>"],` + rid + `}`, "upgrade finish --trailer=" + Trailer + " --trailer=Co-Authored-By: Olive <olive@example.test> --json", ""},
			"upgrade.abandon": {`{` + rid + `}`, "upgrade abandon --json", ""},
			// S-1021: a block restored, approved as it is, or talked about
			"upgrade.block": {`{"path":"./CLAUDE.md","block":2,"action":"say","text":" --keep the build line\nand the test line ",` + rid + `}`, "upgrade block --say=--keep the build line\nand the test line --json -- CLAUDE.md 2", ""},
			// S-1027, ADR-0400 §8: a story's rebase merge, its reads answered in flai serve's process, its block
			// action flai upgrade block --story under the rebase-merge host action
			"merge.status": {`{"story":"S-0042"}`, "", ""},
			"merge.file":   {`{"story":"S-0042","path":"flai/cmd/root.go"}`, "", ""},
			"merge.block":  {`{"story":"S-0042","path":"./flai/cmd/root.go","block":1,"action":"restore",` + rid + `}`, "upgrade block --story=S-0042 --restore --json -- flai/cmd/root.go 1", ""},
		},
		refused: map[string][]string{
			// S-1019: no field the method does not name, a path of the session from the project's root, a ref and
			// variables that are no flag, paths or all but not both, trailers of one line; refused before flai runs
			"upgrade.status": {`"--force"`, `[]`, `{"path":"CLAUDE.md"}`, `{` + rid + `}`},
			"upgrade.file": {`{}`, `{"path":""}`, `{"path":"../x"}`, `{"path":"a/../../x"}`, `{"path":"/etc/passwd"}`, `{"path":"-x"}`, `{"path":"a\nb"}`,
				`{"path":["CLAUDE.md"]}`, `{"path":"CLAUDE.md","all":true}`},
			"upgrade.start": {`{"ref":"--help",` + rid + `}`, `{"ref":"1.2.0 --force",` + rid + `}`, `{"ref":"a..b",` + rid + `}`, `{"vars":["team"],` + rid + `}`,
				`{"vars":["=billing"],` + rid + `}`, `{"vars":["--template=x=1"],` + rid + `}`, `{"vars":["team=a\nb"],` + rid + `}`, `{"vars":"team=billing",` + rid + `}`,
				`{"force":true,` + rid + `}`, `["--force"]`, `{"ref":"1.2.0"}`},
			"upgrade.approve": {`{` + rid + `}`, `{"paths":[],` + rid + `}`, `{"paths":["CLAUDE.md"],"all":true,` + rid + `}`, `{"paths":["../x"],` + rid + `}`,
				`{"paths":["/etc/passwd"],` + rid + `}`, `{"paths":[""],` + rid + `}`, `{"paths":["--all"],` + rid + `}`, `{"paths":"CLAUDE.md",` + rid + `}`,
				`{"all":"yes",` + rid + `}`, `{"all":true}`},
			"upgrade.finish": {`{"trailers":["not a trailer"],` + rid + `}`, `{"trailers":["Signed-off-by: a\nb"],` + rid + `}`, `{"trailers":["--no-verify: x"],` + rid + `}`,
				`{"trailers":"Signed-off-by: a",` + rid + `}`, `{"push":true,` + rid + `}`, `{}`},
			"upgrade.abandon": {`"--force"`, `{"keep":true,` + rid + `}`, `{}`},
			// S-1021: a path of the session, a block from 1, one of the three actions, text for say alone and not blank
			"upgrade.block": {`{"block":1,"action":"approve",` + rid + `}`, `{"path":"../x","block":1,"action":"approve",` + rid + `}`, `{"path":"-x","block":1,"action":"approve",` + rid + `}`,
				`{"path":"CLAUDE.md","action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":0,"action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":-1,"action":"approve",` + rid + `}`,
				`{"path":"CLAUDE.md","block":"1","action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":1.5,"action":"approve",` + rid + `}`, `{"path":"CLAUDE.md","block":1,` + rid + `}`,
				`{"path":"CLAUDE.md","block":1,"action":"merge",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"--restore",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"say",` + rid + `}`,
				`{"path":"CLAUDE.md","block":1,"action":"say","text":" \n ",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"say","text":"a\u0000b",` + rid + `}`,
				`{"path":"CLAUDE.md","block":1,"action":"restore","text":"why",` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"approve","text":"",` + rid + `}`,
				`{"path":"CLAUDE.md","block":1,"action":"approve","all":true,` + rid + `}`, `{"path":"CLAUDE.md","block":1,"action":"approve"}`},
			// S-1027: a story's ID as flai writes it, a path of its merge, and the block's checks as upgrade.block's
			"merge.status": {`{}`, `{"story":"s-42"}`, `{"story":"S-0042 --json"}`, `{"story":"--help"}`, `{"story":"S-0042","path":"x"}`, `"S-0042"`},
			"merge.file": {`{"path":"CLAUDE.md"}`, `{"story":"S-0042"}`, `{"story":"S-0042","path":"../x"}`, `{"story":"S-0042","path":"-x"}`,
				`{"story":"../S-0042","path":"CLAUDE.md"}`, `{"story":"S-0042","path":"CLAUDE.md","block":1}`},
			"merge.block": {`{"path":"CLAUDE.md","block":1,"action":"approve",` + rid + `}`, `{"story":"--all","path":"CLAUDE.md","block":1,"action":"approve",` + rid + `}`,
				`{"story":"S-0042","path":"../x","block":1,"action":"approve",` + rid + `}`, `{"story":"S-0042","path":"CLAUDE.md","block":0,"action":"approve",` + rid + `}`,
				`{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"merge",` + rid + `}`, `{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"say","text":" ",` + rid + `}`,
				`{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"restore","text":"why",` + rid + `}`, `{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"approve"}`},
		},
	})
}

// fakeGit answers git ls-remote with out, or err, and records each call.
type fakeGit struct {
	out   string
	err   error
	calls []string
}

func (g *fakeGit) Run(dir, name string, args ...string) (string, error) {
	g.calls = append(g.calls, strings.Join(append([]string{name}, args...), " "))
	return g.out, g.err
}

func (g *fakeGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g *fakeGit) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

// lsRemote is git ls-remote --symref's answer for a template with three
// release tags, a tag that is no release, and its default branch.
const lsRemote = "ref: refs/heads/main\tHEAD\n" +
	"1111111111111111111111111111111111111111\tHEAD\n" +
	"1111111111111111111111111111111111111111\trefs/heads/main\n" +
	"2222222222222222222222222222222222222222\trefs/tags/v1.0.3\n" +
	"3333333333333333333333333333333333333333\trefs/tags/v1.1.0\n" +
	"3333333333333333333333333333333333333333\trefs/tags/v1.1.0^{}\n" +
	"4444444444444444444444444444444444444444\trefs/tags/v1.0.10\n" +
	"5555555555555555555555555555555555555555\trefs/tags/nightly\n"

// dock is a project whose manifest names the template repo at version 1.0.2.
func dock(t *testing.T, repo string) channel.Project {
	t.Helper()
	root := t.TempDir()
	m := "version: 1\nname: Dock\nkey: dock\nowner: olive\n" +
		"template:\n  repo: " + repo + "\n  ref: \"\"\n  version: 1.0.2\n  applied: 2026-12-01T00:00:00Z\n" +
		"layout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(filepath.Join(root, manifest.File), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	return channel.Project{Key: "dock", Name: "Dock", Root: root}
}

// upgradeHost is a host whose template-upgrade action is on when on says
// so, journalling into journal.
func upgradeHost(on bool, journal *[]Entry) Host {
	return Host{
		Enabled: func(action, _ string) bool { return on && action == ActionTemplateUpgrade },
		Record:  func(e Entry) { *journal = append(*journal, e) },
	}
}

// askUpgrade calls method of the template upgrade's methods in p with
// params, listing the template's tags with git and running flai with run,
// and decodes its answer into into, failing when the answer names a path of
// the host under p.Root.
func askUpgrade(t *testing.T, git execx.Runner, run Runner, host Host, p channel.Project, method, params string, into any) *channel.Error {
	t.Helper()
	m := methodsFrom(upgradeSpecs(func(context.Context) execx.Runner { return git }), run, func() time.Time { return t0 }, host)[method]
	if m == nil {
		t.Fatalf("no method %s", method)
	}
	res, e := m(context.Background(), p, json.RawMessage(params))
	if e != nil {
		return e
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), p.Root) {
		t.Errorf("%s names a path on the host:\n%s", method, data)
	}
	if into != nil {
		if err := json.Unmarshal(data, into); err != nil {
			t.Fatalf("%s: %v\n%s", method, err, data)
		}
	}
	return nil
}

// openSession writes a session in p's main checkout from 1.0.2 to 1.1.0
// whose one file, CLAUDE.md, changed on both sides at its second line, as
// flai upgrade start leaves it: its base, template, and project copies kept,
// and the worktree's file the new template's.
func openSession(t *testing.T, p channel.Project) {
	t.Helper()
	copies := map[string]string{
		upgrade.BaseDir:     "# Dock\nold rule\nend\n",
		upgrade.TemplateDir: "# Dock\ntemplate rule\nend\n",
		upgrade.ProjectDir:  "# Dock\nproject rule\nend\n",
		upgrade.WorktreeDir: "# Dock\ntemplate rule\nend\n",
	}
	for dir, text := range copies {
		full := filepath.Join(upgrade.StatePath(p.Root), dir, "CLAUDE.md")
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := &upgrade.Session{From: "1.0.2", To: "1.1.0", Ref: "v1.1.0", Repo: "https://example.test/template.git",
		Branch: upgrade.BranchName("1.1.0"), Worktree: upgrade.WorktreePath(p.Root), StartCommit: "abc1234", AppliedCommit: "def5678",
		StartedBy: "olive", StartedAt: "2026-12-19T10:00:00Z", BaseRendered: true,
		Files: []upgrade.File{{Path: "CLAUDE.md", Class: "conflict", Status: upgrade.StatusPending, HasBase: true}}}
	if err := upgrade.Save(p.Root, s); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeMethodsAreTwoReadsAndFiveWritesUnderTheTemplateUpgradeAction(t *testing.T) {
	specs := upgradeSpecs(systemGit)
	for _, name := range []string{"upgrade.status", "upgrade.file"} {
		if sp := specs[name]; sp.action != "" || !sp.reads || sp.do == nil {
			t.Errorf("%s is a read, answered in this process whatever the action says: %+v", name, sp)
		}
	}
	for _, name := range []string{"upgrade.start", "upgrade.approve", "upgrade.block", "upgrade.finish", "upgrade.abandon"} {
		if sp := specs[name]; sp.action != ActionTemplateUpgrade || sp.reads || sp.do != nil || sp.describe == nil || sp.exits[1] != Rule {
			t.Errorf("%s is a write under the template-upgrade action that runs flai upgrade, its exit 1 a Rule: %+v", name, sp)
		}
	}
	for name, long := range map[string]bool{"upgrade.start": true, "upgrade.finish": true, "upgrade.approve": false, "upgrade.block": false, "upgrade.abandon": false} {
		if got := specs[name].detachTimeout > 0; got != long {
			t.Errorf("%s detached %v, want %v: a start and a finish can outlast the request's connection", name, got, long)
		}
	}
}

// ADR-0398 §8: upgrade.status answers the version the project is at, its
// lock's over its manifest's, and the newest release tag of a git template,
// listed with git ls-remote, with no session open.
func TestUpgradeStatusAnswersTheVersionsWithNoSessionOpen(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	git := &fakeGit{out: lsRemote}
	var st UpgradeStatus
	if e := askUpgrade(t, git, nil, Host{}, p, "upgrade.status", `{}`, &st); e != nil {
		t.Fatal(e)
	}
	if st.At != "1.0.2" || st.Newest != "1.1.0" || st.NewestRef != "v1.1.0" || st.NewestWhy != "" || st.Template != "https://example.test/template.git" || st.Session != nil {
		t.Errorf("upgrade.status answered %+v, want at 1.0.2 (the manifest's), newest 1.1.0 as v1.1.0, and no session", st)
	}
	if len(git.calls) != 1 || !strings.HasPrefix(git.calls[0], "git ls-remote --symref https://example.test/template.git") {
		t.Errorf("listed the tags with %v, want one git ls-remote of the template", git.calls)
	}
	if err := lock.Save(p.Root, &lock.Lock{Template: lock.Template{Repo: "https://example.test/template.git", Version: "1.0.3"}}); err != nil {
		t.Fatal(err)
	}
	if e := askUpgrade(t, git, nil, Host{}, p, "upgrade.status", ``, &st); e != nil || st.At != "1.0.3" {
		t.Errorf("with a lock at 1.0.3: %+v %v, want at the lock's version", st, e)
	}
}

// A local template directory, named from the project's root, offers the
// version its template.yaml names, with no git run.
func TestUpgradeStatusReadsALocalTemplatesVersion(t *testing.T) {
	p := dock(t, "./template")
	dir := filepath.Join(p.Root, "template")
	if err := os.MkdirAll(filepath.Join(dir, template.RootDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, template.ManifestFile), []byte("version: 2.4.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git := &fakeGit{}
	var st UpgradeStatus
	if e := askUpgrade(t, git, nil, Host{}, p, "upgrade.status", `{}`, &st); e != nil {
		t.Fatal(e)
	}
	if st.Newest != "2.4.0" || st.NewestRef != "" || st.NewestWhy != "" || len(git.calls) != 0 {
		t.Errorf("a local template: %+v, git %v; want newest 2.4.0 from its template.yaml, with no git run", st, git.calls)
	}
}

// When the newest version cannot be told, upgrade.status says why and still
// answers the rest.
func TestUpgradeStatusSaysWhyItCannotTellTheNewest(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	openSession(t, p)
	for name, c := range map[string]struct {
		git  *fakeGit
		want string
	}{
		"a listing that fails": {&fakeGit{err: errors.New("could not resolve host")}, "could not resolve host"},
		"no release tags":      {&fakeGit{out: "ref: refs/heads/main\tHEAD\n1111111111111111111111111111111111111111\trefs/heads/main\n"}, "has no release tags"},
	} {
		var st UpgradeStatus
		if e := askUpgrade(t, c.git, nil, Host{}, p, "upgrade.status", `{}`, &st); e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		if st.Newest != "" || !strings.Contains(st.NewestWhy, c.want) || st.At != "1.0.2" || st.Session == nil {
			t.Errorf("%s: %+v, want no newest, why saying %q, and the rest answered", name, st, c.want)
		}
	}
}

// upgrade.status answers the open session as flai upgrade status --json
// prints it, upgrade.StatusOf, with its worktree from the project's root.
func TestUpgradeStatusAnswersTheOpenSession(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	openSession(t, p)
	var st UpgradeStatus
	if e := askUpgrade(t, &fakeGit{out: lsRemote}, nil, Host{}, p, "upgrade.status", `{}`, &st); e != nil {
		t.Fatal(e)
	}
	want, err := upgrade.StatusOf(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	want.Session.Worktree = ".flai-cache/upgrade/worktree"
	if got, wanted := mustJSON(t, st.Session), mustJSON(t, want); got != wanted {
		t.Errorf("the session answered\n  %s\nwant\n  %s", got, wanted)
	}
	if st.Session == nil || len(st.Session.Files) != 1 || st.Session.Files[0].Status != upgrade.StatusPending || st.Session.Pending != 1 || len(st.Session.Files[0].Counts) == 0 {
		t.Errorf("the session's file, its status, and its counts per class: %+v", st.Session)
	}
}

// upgrade.file answers a file's lines with their classes and its blocks with
// their decisions, as flai upgrade status <path> --json prints them; a path
// the session does not hold is not found, and with no session open it is
// refused.
func TestUpgradeFileAnswersAFilesLinesAndBlocks(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	if e := askUpgrade(t, nil, nil, Host{}, p, "upgrade.file", `{"path":"CLAUDE.md"}`, nil); e == nil || e.Code != Rule || !strings.Contains(e.Message, "no template upgrade session is open") {
		t.Errorf("with no session open: %+v, want a Rule saying none is", e)
	}
	openSession(t, p)
	var fb upgrade.FileBlocks
	if e := askUpgrade(t, nil, nil, Host{}, p, "upgrade.file", `{"path":"./CLAUDE.md"}`, &fb); e != nil {
		t.Fatal(e)
	}
	want, err := upgrade.StartBlocks(p.Root, "CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	if got, wanted := mustJSON(t, fb), mustJSON(t, want); got != wanted {
		t.Errorf("upgrade.file answered\n  %s\nwant\n  %s", got, wanted)
	}
	if len(fb.Blocks) == 0 || fb.Blocks[0].Decision != upgrade.DecisionOpen || len(fb.Lines) == 0 || fb.Lines[0].Class == "" {
		t.Errorf("CLAUDE.md, changed on both sides, has an open block and classed lines: %+v", fb)
	}
	if e := askUpgrade(t, nil, nil, Host{}, p, "upgrade.file", `{"path":"README.md"}`, nil); e == nil || e.Code != NotFound || !strings.Contains(e.Message, "upgrade.status lists") {
		t.Errorf("a path the session does not hold: %+v, want not found", e)
	}
}

// S-1021, ADR-0398 §3, §6: upgrade.file answers each block's conversation,
// oldest first, and classes settled the lines of a block whose decision
// settles it, as flai upgrade status <path> --json prints them.
func TestUpgradeFileAnswersABlocksConversationAndItsSettledLines(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	openSession(t, p)
	said := []upgrade.Message{
		{Author: "olive", At: "2026-12-19T10:05:00Z", Text: "keep the project's rule"},
		{Author: "merger", At: "2026-12-19T10:06:00Z", Text: "kept it in place of the template's"},
	}
	for _, m := range said {
		at, err := time.Parse(time.RFC3339, m.At)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := upgrade.Say(p.Root, "CLAUDE.md", 1, m.Text, m.Author, at); err != nil {
			t.Fatal(err)
		}
	}
	var fb upgrade.FileBlocks
	if e := askUpgrade(t, nil, nil, Host{}, p, "upgrade.file", `{"path":"CLAUDE.md"}`, &fb); e != nil {
		t.Fatal(e)
	}
	if len(fb.Blocks) != 1 || mustJSON(t, fb.Blocks[0].Conversation) != mustJSON(t, said) {
		t.Fatalf("upgrade.file answered the blocks %+v, want block 1 with its conversation of two messages %+v", fb.Blocks, said)
	}
	if classes(fb.Lines)[upgrade.ClassSettled] != 0 {
		t.Errorf("an open block's lines are classed settled: %+v", fb.Lines)
	}
	if _, err := upgrade.Restore(p.Root, "CLAUDE.md", 1, "olive", t0); err != nil {
		t.Fatal(err)
	}
	if e := askUpgrade(t, nil, nil, Host{}, p, "upgrade.file", `{"path":"CLAUDE.md"}`, &fb); e != nil {
		t.Fatal(e)
	}
	if fb.Blocks[0].Decision != upgrade.DecisionRestored || len(fb.Blocks[0].Conversation) != 2 {
		t.Errorf("block 1 once restored: %+v, want restored with its conversation kept", fb.Blocks[0])
	}
	if classes(fb.Lines)[upgrade.ClassSettled] == 0 {
		t.Errorf("a restored block's lines are not classed settled: %+v", fb.Lines)
	}
	for _, l := range fb.Lines {
		if l.Text == "project rule" && l.Class != upgrade.ClassSettled {
			t.Errorf("the project's line restored is classed %q, want settled: %+v", l.Class, fb.Lines)
		}
	}
}

// classes counts lines by class.
func classes(lines []upgrade.Line) map[string]int {
	out := map[string]int{}
	for _, l := range lines {
		out[l.Class]++
	}
	return out
}

// mustJSON is v as JSON.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ADR-0398 §4: with the template-upgrade host action off, each write is
// refused, saying what enables it, journalled as disabled, and runs nothing.
func TestUpgradeWritesAreRefusedWithTheirHostActionOff(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	for name, params := range map[string]string{
		"upgrade.start":   `{"ref":"1.1.0","request_id":"req-00000001"}`,
		"upgrade.approve": `{"all":true,"request_id":"req-00000002"}`,
		"upgrade.finish":  `{"request_id":"req-00000003"}`,
		"upgrade.abandon": `{"request_id":"req-00000004"}`,
		"upgrade.block":   `{"path":"CLAUDE.md","block":1,"action":"say","text":"keep it","request_id":"req-00000005"}`,
	} {
		journal := []Entry{}
		rec := &recorder{}
		e := askUpgrade(t, nil, rec.run, upgradeHost(false, &journal), p, name, params, nil)
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable template-upgrade") || len(rec.runs) != 0 {
			t.Errorf("%s with the action off: %+v, ran %d command(s)", name, e, len(rec.runs))
		}
		if len(journal) != 1 || journal[0].Action != ActionTemplateUpgrade || journal[0].Outcome != "disabled" || journal[0].Method != name {
			t.Errorf("%s journalled %+v, want one disabled entry", name, journal)
		}
	}
}

// Each write runs its flai upgrade command in the main checkout and answers
// its --json, journalled with what it did; the command's refusal, exit 1, is
// a Rule in flai's words, journalled as refused.
func TestUpgradeWritesRunTheSessionsCommands(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	for name, c := range map[string]struct {
		params, args, out, detail string
	}{
		"upgrade.start": {`{"request_id":"req-00000001"}`, "upgrade start --json",
			`{"from":"1.0.2","to":"1.1.0","branch":"template-upgrade/v1.1.0","files":[{"path":"CLAUDE.md"}]}`,
			"started the template upgrade from 1.0.2 to 1.1.0 on template-upgrade/v1.1.0, 1 file(s) pending"},
		"upgrade.approve": {`{"all":true,"request_id":"req-00000002"}`, "upgrade approve --all --json", `{"approved":["CLAUDE.md","docs/a.md"]}`,
			"approved 2 file(s) of the template upgrade: CLAUDE.md, docs/a.md"},
		"upgrade.finish": {`{"request_id":"req-00000003"}`, "upgrade finish --trailer=" + Trailer + " --json",
			`{"session":{"from":"1.0.2","to":"1.1.0"},"commit":"abc1234"}`, "landed the template upgrade from 1.0.2 to 1.1.0 on main as abc1234"},
		"upgrade.abandon": {`{"request_id":"req-00000004"}`, "upgrade abandon --json", `{"from":"1.0.2","to":"1.1.0"}`,
			"abandoned the template upgrade from 1.0.2 to 1.1.0; main is as it was"},
		// S-1021: each of a block's three actions, restore and approve answering the decision recorded, say
		// the message added and the block's conversation
		"upgrade.block restore": {`{"path":"CLAUDE.md","block":2,"action":"restore","request_id":"req-00000006"}`, "upgrade block --restore --json -- CLAUDE.md 2",
			`{"path":"CLAUDE.md","block":2,"kind":"conflict","decision":"restored","by":"olive"}`, "restored block 2 of CLAUDE.md in the template upgrade; it is settled"},
		"upgrade.block approve": {`{"path":"CLAUDE.md","block":1,"action":"approve","request_id":"req-00000007"}`, "upgrade block --approve --json -- CLAUDE.md 1",
			`{"path":"CLAUDE.md","block":1,"kind":"project-dropped","decision":"approved","by":"olive"}`, "approved block 1 of CLAUDE.md in the template upgrade; it is settled"},
		"upgrade.block say": {`{"path":"CLAUDE.md","block":1,"action":"say","text":"keep the build line","request_id":"req-00000008"}`, "upgrade block --say=keep the build line --json -- CLAUDE.md 1",
			`{"path":"CLAUDE.md","block":1,"message":{"author":"olive","text":"keep the build line"},"conversation":[{"author":"merger"},{"author":"olive"}]}`,
			"added olive's message to the conversation on block 1 of CLAUDE.md in the template upgrade, 2 message(s) now"},
	} {
		journal := []Entry{}
		rec := &recorder{ran: Ran{Stdout: []byte(c.out)}}
		var w Written
		method, _, _ := strings.Cut(name, " ")
		if e := askUpgrade(t, nil, rec.run, upgradeHost(true, &journal), p, method, c.params, &w); e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != c.args || rec.runs[0].Dir != p.Root {
			t.Errorf("%s ran %+v, want %q in the main checkout", name, rec.runs, c.args)
		}
		if string(w.Data) != c.out {
			t.Errorf("%s answered %s, want flai's %s", name, w.Data, c.out)
		}
		if len(journal) != 1 || journal[0].Outcome != "done" || journal[0].Detail != c.detail {
			t.Errorf("%s journalled %+v, want done: %s", name, journal, c.detail)
		}
	}
	refusal := "finish the template upgrade: 1 file(s) pending: CLAUDE.md; approve them with flai upgrade approve"
	journal := []Entry{}
	rec := &recorder{ran: Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": refusal}}}}
	e := askUpgrade(t, nil, rec.run, upgradeHost(true, &journal), p, "upgrade.finish", `{"request_id":"req-00000005"}`, nil)
	if e == nil || e.Code != Rule || e.Message != refusal {
		t.Errorf("flai's refusal: %+v, want a Rule in flai's words", e)
	}
	if len(journal) != 1 || journal[0].Outcome != "refused" || journal[0].Detail != refusal {
		t.Errorf("flai's refusal journalled %+v, want refused with its words", journal)
	}
}

// serveChannel serves methods for p through a channel.Client connected to a
// stand-in dashboard and answers the dashboard's side of the connection, so
// that each call reaches its method as the dashboard sends it, with the
// project's key as project in its params.
func serveChannel(t *testing.T, p channel.Project, methods map[string]channel.Method) *channeltest.Conn {
	t.Helper()
	dash := channeltest.New(t, "s3cret")
	client := &channel.Client{URL: dash.URL, Key: []byte("s3cret"), Project: p, Methods: methods,
		Version: "test", PingEvery: time.Hour, MinBackoff: 10 * time.Millisecond, MaxBackoff: 40 * time.Millisecond, ReleaseKeys: dash.Keys}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		client.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return dash.Wait(t)
}

// I-0507: the dashboard sends every call through the channel with the
// project's key as project in its params, and the template upgrade's
// methods decode their params strictly, so each was refused with params:
// unknown field "project" until the channel removed the key after checking
// it. Each method, called through the channel as the dashboard calls it,
// with the template-upgrade action on and an open session, is answered.
func TestUpgradeMethodsAnswerThroughTheChannelWithTheProjectKeyInTheirParams(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	openSession(t, p)
	// stub answers each write as flai upgrade --json would, keeping nothing,
	// since the channel runs each call on a goroutine of its own
	stub := func(context.Context, Run) (Ran, error) { return Ran{Stdout: []byte(`{}`)}, nil }
	host := Host{Enabled: func(action, _ string) bool { return action == ActionTemplateUpgrade }, Record: func(Entry) {}}
	conn := serveChannel(t, p, methodsFrom(upgradeSpecs(func(context.Context) execx.Runner { return &fakeGit{out: lsRemote} }), stub, func() time.Time { return t0 }, host))
	for _, c := range []struct{ method, params string }{
		{"upgrade.status", `{"project":"dock"}`},
		{"upgrade.file", `{"project":"dock","path":"CLAUDE.md"}`},
		{"upgrade.start", `{"project":"dock","ref":"1.1.0","vars":["team=billing"],"request_id":"req-00000011"}`},
		{"upgrade.approve", `{"project":"dock","paths":["CLAUDE.md"],"request_id":"req-00000012"}`},
		{"upgrade.block", `{"project":"dock","path":"CLAUDE.md","block":1,"action":"say","text":"keep it","request_id":"req-00000013"}`},
		{"upgrade.finish", `{"project":"dock","trailers":["Co-Authored-By: Olive <olive@example.test>"],"request_id":"req-00000014"}`},
		{"upgrade.abandon", `{"project":"dock","request_id":"req-00000015"}`},
	} {
		res, e := conn.Ask(t, c.method, c.params)
		switch {
		case e != nil && strings.Contains(e.Message, `unknown field "project"`):
			t.Errorf("%s refused the project key the dashboard adds to every call: %+v", c.method, e)
		case e != nil:
			t.Errorf("%s %s through the channel: %+v", c.method, c.params, e)
		case strings.Contains(string(res), p.Root):
			t.Errorf("%s names a path on the host:\n%s", c.method, res)
		}
	}
}

// mergeStory is the story whose rebase merge these tests read and act on.
const mergeStory = "S-0042"

// openRebaseMerge writes in p's main checkout story S-0042's rebase merge as
// a stop on CLAUDE.md leaves it: its base, main, and story copies kept, and
// the story's worktree holding main's text where both changed the second
// line, one conflict block.
func openRebaseMerge(t *testing.T, p channel.Project) {
	t.Helper()
	wt := filepath.Join(p.Root, ".flai-cache", "worktrees", mergeStory)
	dir := upgrade.RebasePath(p.Root, mergeStory)
	for full, text := range map[string]string{
		filepath.Join(dir, upgrade.BaseDir, "CLAUDE.md"):  "# Dock\nold rule\nend\n",
		filepath.Join(dir, upgrade.MainDir, "CLAUDE.md"):  "# Dock\nmain's rule\nend\n",
		filepath.Join(dir, upgrade.StoryDir, "CLAUDE.md"): "# Dock\nthe story's rule\nend\n",
		filepath.Join(wt, "CLAUDE.md"):                    "# Dock\nmain's rule\nend\n",
	} {
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m := upgrade.RebaseMerge{Story: mergeStory, Worktree: wt, Branch: "story/" + mergeStory, Main: "abc1234", Replayed: "def5678", Round: 1,
		StartedBy: "olive", StartedAt: "2026-12-22T10:00:00Z", StoppedAt: "2026-12-22T10:00:00Z",
		Files: []upgrade.File{{Path: "CLAUDE.md", Class: upgrade.Conflict, Status: upgrade.StatusPending, HasBase: true}}}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, upgrade.SessionFile), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// mergeHost is a host whose rebase-merge action is on when on says so,
// journalling into journal.
func mergeHost(on bool, journal *[]Entry) Host {
	return Host{
		Enabled: func(action, _ string) bool { return on && action == ActionRebaseMerge },
		Record:  func(e Entry) { *journal = append(*journal, e) },
	}
}

// ADR-0400 §8: merge.status and merge.file are reads under no host action,
// and merge.block is a write under rebase-merge, not template-upgrade, that
// runs flai upgrade block --story, its exit 1 a Rule.
func TestMergeMethodsAreTwoReadsAndAWriteUnderTheRebaseMergeAction(t *testing.T) {
	specs := upgradeSpecs(systemGit)
	for _, name := range []string{"merge.status", "merge.file"} {
		if sp := specs[name]; sp.action != "" || !sp.reads || sp.do == nil {
			t.Errorf("%s is a read, answered in this process whatever the action says: %+v", name, sp)
		}
	}
	if sp := specs["merge.block"]; sp.action != ActionRebaseMerge || sp.reads || sp.do != nil || sp.describe == nil || sp.exits[1] != Rule || sp.detachTimeout != 0 {
		t.Errorf("merge.block is a write under the rebase-merge action that runs flai upgrade, its exit 1 a Rule: %+v", sp)
	}
	if !DashboardSees(ActionRebaseMerge) || !strings.Contains(Actions[ActionRebaseMerge], "story's worktree") {
		t.Errorf("the dashboard is not told what rebase-merge lets flai do: %q", Actions[ActionRebaseMerge])
	}
}

// ADR-0400 §8: merge.status answers no merge for a story with none open, and
// a story's open merge as flai upgrade status --story --json prints it,
// upgrade.StatusIn, with its worktree from the project's root.
func TestMergeStatusAnswersAStorysRebaseMerge(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	var st MergeStatus
	if e := askUpgrade(t, nil, nil, Host{}, p, "merge.status", `{"story":"S-0042"}`, &st); e != nil || st.Story != mergeStory || st.Merge != nil {
		t.Fatalf("with no merge open: %+v %v, want the story and no merge", st, e)
	}
	openRebaseMerge(t, p)
	if e := askUpgrade(t, nil, nil, Host{}, p, "merge.status", `{"story":"S-0042"}`, &st); e != nil {
		t.Fatal(e)
	}
	want, err := upgrade.StatusIn(upgrade.RebaseStore(p.Root, mergeStory))
	if err != nil {
		t.Fatal(err)
	}
	want.Rebase.Worktree = ".flai-cache/worktrees/S-0042"
	if got, wanted := mustJSON(t, st.Merge), mustJSON(t, want); got != wanted {
		t.Errorf("the merge answered\n  %s\nwant\n  %s", got, wanted)
	}
	if st.Merge == nil || st.Merge.Session != nil || st.Merge.Rebase.Story != mergeStory || st.Merge.Pending != 1 || st.Merge.BlockCounts[upgrade.DecisionOpen] != 1 {
		t.Errorf("the story's merge, one pending file with one open block: %+v", st.Merge)
	}
	if e := askUpgrade(t, nil, nil, Host{}, p, "merge.status", `{"story":"S-0043"}`, &st); e != nil || st.Story != "S-0043" || st.Merge != nil {
		t.Errorf("another story: %+v %v, want it and no merge", st, e)
	}
}

// ADR-0400 §8: merge.file answers a file of a story's merge, its blocks with
// the main and story sides and their conversations, as flai upgrade status
// --story <path> --json prints it, the story with it; a path the merge does
// not hold is not found, and a story with none open is refused.
func TestMergeFileAnswersAFilesLinesAndBlocks(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	if e := askUpgrade(t, nil, nil, Host{}, p, "merge.file", `{"story":"S-0042","path":"CLAUDE.md"}`, nil); e == nil || e.Code != Rule || !strings.Contains(e.Message, "no rebase merge is open") {
		t.Errorf("with no merge open: %+v, want a Rule saying none is", e)
	}
	openRebaseMerge(t, p)
	if _, err := upgrade.SayIn(upgrade.RebaseStore(p.Root, mergeStory), "CLAUDE.md", 1, "keep the story's rule", "olive", t0); err != nil {
		t.Fatal(err)
	}
	var got MergeFile
	if e := askUpgrade(t, nil, nil, Host{}, p, "merge.file", `{"story":"S-0042","path":"./CLAUDE.md"}`, &got); e != nil {
		t.Fatal(e)
	}
	want, err := upgrade.StartBlocksIn(upgrade.RebaseStore(p.Root, mergeStory), "CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	if mustJSON(t, got.FileBlocks) != mustJSON(t, want) || got.Story != mergeStory {
		t.Errorf("merge.file answered\n  %s\nwant the story and\n  %s", mustJSON(t, got), mustJSON(t, want))
	}
	if len(got.Blocks) != 1 || got.Blocks[0].Decision != upgrade.DecisionOpen || got.Blocks[0].Template[0] != "main's rule" || got.Blocks[0].Project[0] != "the story's rule" || len(got.Blocks[0].Conversation) != 1 {
		t.Errorf("CLAUDE.md has one open block, main's rule over the story's, with its conversation: %+v", got.Blocks)
	}
	if e := askUpgrade(t, nil, nil, Host{}, p, "merge.file", `{"story":"S-0042","path":"README.md"}`, nil); e == nil || e.Code != NotFound || !strings.Contains(e.Message, "merge.status lists") {
		t.Errorf("a path the merge does not hold: %+v, want not found", e)
	}
}

// ADR-0400 §7: with the rebase-merge host action off, merge.block is refused,
// saying what enables it, journalled as disabled, and runs nothing, even
// with template-upgrade on; on, it runs flai upgrade block --story in the
// main checkout and is journalled with what it did.
func TestMergeBlockIsRefusedWithItsHostActionOff(t *testing.T) {
	p := dock(t, "https://example.test/template.git")
	params := `{"story":"S-0042","path":"CLAUDE.md","block":1,"action":"approve","request_id":"req-00000021"}`
	for name, host := range map[string]func(*[]Entry) Host{
		"off":                    func(j *[]Entry) Host { return mergeHost(false, j) },
		"template-upgrade alone": func(j *[]Entry) Host { return upgradeHost(true, j) },
	} {
		journal := []Entry{}
		rec := &recorder{}
		e := askUpgrade(t, nil, rec.run, host(&journal), p, "merge.block", params, nil)
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable rebase-merge") || len(rec.runs) != 0 {
			t.Errorf("%s: %+v, ran %d command(s), want refused as disabled", name, e, len(rec.runs))
		}
		if len(journal) != 1 || journal[0].Action != ActionRebaseMerge || journal[0].Outcome != "disabled" || journal[0].Method != "merge.block" {
			t.Errorf("%s journalled %+v, want one disabled entry under rebase-merge", name, journal)
		}
	}
	journal := []Entry{}
	rec := &recorder{ran: Ran{Stdout: []byte(`{"story":"S-0042","staged":["CLAUDE.md"],"path":"CLAUDE.md","block":1,"kind":"conflict","decision":"approved","by":"olive"}`)}}
	var w Written
	if e := askUpgrade(t, nil, rec.run, mergeHost(true, &journal), p, "merge.block", params, &w); e != nil {
		t.Fatal(e)
	}
	if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "upgrade block --story=S-0042 --approve --json -- CLAUDE.md 1" || rec.runs[0].Dir != p.Root {
		t.Errorf("ran %+v, want flai upgrade block --story in the main checkout", rec.runs)
	}
	want := "approved block 1 of CLAUDE.md in S-0042's rebase merge; it is settled; every file is approved, and 1 staged in the story's worktree for its next sync to continue the rebase"
	if len(journal) != 1 || journal[0].Outcome != "done" || journal[0].Detail != want {
		t.Errorf("journalled %+v, want done: %s", journal, want)
	}
}
