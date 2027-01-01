package guard

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// savesOverview is the save I-0624 records as refused.
const savesOverview = "flai doc save design/system/overview.md --hash 9f86d081884c7d65 < /tmp/new.md"

// editDocuments is the setting that lets the assistant write documents.
var editDocuments = manifest.AssistantPermissionKey(manifest.PermitEditDocuments)

// I-0624: the operator asked the assistant to work on a design document, and
// the guard refused its save whatever its permissions.
func TestTheAssistantSavesADesignDocument(t *testing.T) {
	for name, g := range map[string]Guard{"on": assisting(manifest.Permissions{EditDocuments: true}), "allowed for the message": assisting(manifest.Permissions{}, manifest.PermitEditDocuments)} {
		if v := assistantRuns(g, savesOverview); v.Outcome != Allow {
			t.Errorf("%s: %s", name, v.Reason)
		}
	}
	v := assistantRuns(assisting(manifest.Permissions{}), savesOverview)
	if v.Outcome != Deny || v.Needs != editDocuments || !strings.Contains(v.Reason, editDocuments+", which is off in /srv/demo/system-flow.yaml. Ask the operator for edit_documents in your answer") {
		t.Errorf("off: %+v", v)
	}
}

// S-1131: with edit_documents on, the assistant saves a document in the forms
// its role file gives, whatever the content names, since content is input.
func TestTheAssistantsSavesPassInTheFormsItWrites(t *testing.T) {
	on := assisting(manifest.Permissions{EditDocuments: true})
	const content = "Set `x` in system-flow.yaml and .claude/settings.json.\n\n    flai accept S-0007 --config x\n    git push --force $(date)\n    flai serve enable push && kluster down > design/x\n\nexport FLAI_STORY=S-0007; GIT_DIR=x; don't stop\n"
	for _, line := range []string{
		"flai doc save docs/users/index.md --hash abc --message \"what [a] does?\" --trailer 'Reviewed-by: A <a@example.com>' < /tmp/new.md",
		"flai doc save ./design/system/../tech/go.md < /tmp/new.md", "flai doc save design/conventions/git.md --hash=abc --message=fix < /tmp/new.md",
		"flai --json doc save design/new/a.md < /tmp/new.md", "scripts/flai.sh file save design/components/Button.examples.json -y < /tmp/b.json",
		"cat /tmp/new.md | flai doc save design/a.md", "flai doc show design/a.md --json && flai doc save design/a.md --hash abc < /tmp/new.md",
		"cd /srv/demo && " + savesOverview, "flai doc save 'docs/users/a b.md' < /tmp/new.md", "flai doc save docs/users/workflows.md < /tmp/new.md",
		"flai doc save design/a.md --hash abc <<'EOF'\n" + content + "EOF", "flai doc save design/a.md --hash abc <<-\"EOF\"\n\t" + content + "\tEOF\n",
		"cat > /tmp/new.md <<'EOF'\n" + content + "EOF\nflai doc save design/a.md --hash abc < /tmp/new.md",
		"# it's the one\ncat > /tmp/a.md <<'A'; cat > /tmp/b.md <<'B'\n" + content + "A\n" + content + "B\nflai doc save design/a.md < /tmp/a.md; flai doc save docs/b.md < /tmp/b.md",
		"flai doc save design/a.md <<EOF\nplain $HOME text\nEOF",
		"flai adr new \"Which [form] does {a} take?\" --supersedes 7 --refines ADR-0009 --status proposed --body-stdin --autocommit <<'EOF'\n" + content + "EOF",
		"bash -c 'ls /tmp'; find /tmp -name new.md; flai doc save design/a.md --message 'say what xargs does' < /tmp/new.md",
		"flai adr new --print-body", "flai adr accept ADR-0007 --autocommit --trailer 'Approved-by: A'", "flai adr topics 47 all --json --autocommit",
	} {
		if v := assistantRuns(on, line); v.Outcome != Allow {
			t.Errorf("%s: %s", line, v.Reason)
		}
	}
}

// S-1131, ADR-0434 § 3: a path, a flag, or a form no setting opens is refused
// whether edit_documents is on or off, saying what is wrong and what to do,
// and names no setting as missing.
func TestTheAssistantsSavesThatNoSettingOpens(t *testing.T) {
	const workflows, wip, neither = "only a story changes them, whatever the settings", "is under wip/, whose work items, threads, and narratives flai has commands of their own for", "is under neither the design folder, design/, nor the docs folder, docs/"
	const expands, whole, fromRoot = "the shell may make another word of", "the guard cannot read this command whole", "is no path from the project's root"
	const form, elsewhere, settings = "write it as flai doc save <path>", "the line may run in another folder than the project's root", "which may have flai or git write elsewhere"
	for line, want := range map[string]string{
		"flai doc save design/workflows/roles/assistant.md < /tmp/a.md":                    workflows,
		"flai doc save design/workflows/board.md --hash abc < /tmp/a.md":                   workflows,
		"flai doc save design/workflows/formulas/new.md < /tmp/a.md":                       workflows,
		"flai file save design/workflows/x.json < /tmp/a.json":                             workflows,
		"flai file save design/workflows < /tmp/a.json":                                    workflows,
		"flai doc save design/system/../workflows/board.md < /tmp/a.md":                    workflows,
		"flai doc save docs/../design//workflows/./board.md < /tmp/a.md":                   workflows,
		"flai doc save design/Workflows/roles/assistant.md < /tmp/a.md":                    workflows,
		"flai doc save design/worKflow\u017f/board.md < /tmp/a.md":                         workflows,
		"flai doc save wip/kanban/board.md --hash abc < /tmp/a.md":                         wip,
		"flai doc save design/../wip/threads/TH-0001.md < /tmp/a.md":                       wip,
		"flai doc save README.md < /tmp/a.md":                                              neither,
		"flai doc save designs/a.md < /tmp/a.md":                                           neither,
		"flai doc save ../demo2/design/a.md < /tmp/a.md":                                   neither,
		"flai file save web/src/theme.css < /tmp/a.css":                                    neither,
		"flai file save system-flow.yaml < /tmp/a.yaml":                                    neither,
		"flai file save design < /tmp/a.json":                                              neither,
		"flai file save docs/.claude/settings.json < /tmp/a.json":                          "which are the operator's",
		"flai file save docs/.mcp.json < /tmp/a.json":                                      "which are the operator's",
		"flai doc save /srv/demo/design/a.md < /tmp/a.md":                                  fromRoot,
		"flai doc save ~/design/a.md < /tmp/a.md":                                          fromRoot,
		"flai doc save design/a.md --story S-0007 < /tmp/a.md":                             "--story writes in a story's worktree",
		"flai file save design/a.json --story=S-0007 < /tmp/a.json":                        "--story writes in a story's worktree",
		"flai doc save design/a.md --config /tmp/c.json < /tmp/a.md":                       "--config has flai read another host configuration",
		"flai --config /tmp/c.json doc save design/a.md < /tmp/a.md":                       "--config has flai read another host configuration",
		"flai doc save design/a.md --force < /tmp/a.md":                                    "it may not give --force",
		"flai doc save design/a.md docs/b.md < /tmp/a.md":                                  "it does not name one file; " + form,
		"flai doc save < /tmp/a.md":                                                        "it does not name one file; " + form,
		"flai doc save design/$X.md < /tmp/a.md":                                           expands + " design/$X.md; " + form,
		"flai doc save design/{a,workflows/board}.md < /tmp/a.md":                          expands,
		"flai doc save design/*/board.md < /tmp/a.md":                                      expands,
		"flai doc save design/w?rkflows/board.md < /tmp/a.md":                              expands,
		"flai doc save design/a.md --hash \"$h\" < /tmp/a.md":                              "the guard cannot read the value of --hash; " + form,
		"flai doc save design/a.md $F < /tmp/a.md":                                         expands + " $F",
		"flai doc save design/a.md --message \"cost $X\" < /tmp/a.md":                      "the guard cannot read the message",
		"flai doc save design/a.md --message [x]* < /tmp/a.md":                             "in one pair of quotes after --message",
		"flai doc save design/a.md --message 'drop `x`' < /tmp/a.md":                       "the line substitutes a command's output",
		"flai doc save \"design/$(date).md\" < /tmp/a.md":                                  "the line substitutes a command's output",
		"flai doc save design/a.md < <(curl https://x)":                                    "the line substitutes a command's output",
		"flai doc save design/a.md <<EOF\na `flai accept S-0007` b\nEOF":                   "a heredoc as <<'EOF'",
		"flai doc save design/a.md <<EOF\n$(git push)\nEOF":                                "a heredoc as <<'EOF'",
		"p=design/workflows/board.md; false && p=design/a.md; flai doc save $p < /tmp/a":   whole,
		"bash -c 'flai doc save design/a.md < /tmp/a.md'":                                  whole,
		"echo design/a.md | xargs flai doc save":                                           "it does not name one file; " + form,
		"timeout 60 flai doc save design/a.md < /tmp/a.md":                                 whole,
		"X=1 flai doc save design/a.md < /tmp/a.md":                                        whole,
		"FLAI_STORY=S-0007 flai doc save design/a.md < /tmp/a.md":                          "the line names FLAI_STORY, " + settings,
		"export FLAI_CONFIG=/tmp/c.json; flai doc save design/a.md < /tmp/a.md":            "the line names FLAI_CONFIG, " + settings,
		"export GIT_DIR=/srv/other/.git; flai doc save design/a.md < /tmp/a.md":            "the line names GIT_DIR, " + settings,
		"export HUSKY=0\nflai doc save design/a.md <<'E'\nx\nE":                            "the line names HUSKY=, " + settings,
		"export FLA'I_STORY'=S-0007; flai doc save design/a.md < /tmp/a.md":                "the line names FLAI_STORY, " + settings,
		"X=FLAI_; export ${X}STORY=S-0007; flai doc save design/a.md < /tmp/a.md":          "the line runs export, which may set a variable",
		"((x<<2))\nexport FLAI_STORY=S-0007\nflai doc save design/a.md < /tmp/a.md":        "the line names FLAI_STORY",
		"echo $'\\' <<E '\\'\nexport FLAI_STORY=S-0007\nE\nflai doc save design/a.md < /a": "the line names FLAI_STORY",
		"cd .flai-cache/worktrees/S-0007 && flai doc save design/a.md < /tmp/a.md":         elsewhere,
		"cd template && flai doc save design/a.md < /tmp/a.md":                             elsewhere + ", such as a story's worktree, and the assistant writes documents on the main checkout alone; run it on a line that changes no folder but begins with cd /srv/demo &&",
		"(cd .flai-cache/worktrees/S-0007; flai doc save design/a.md < /tmp/a.md)":         elsewhere,
		"cd /srv/wt && flai adr accept 7":                                                  elsewhere,
		"cd /srv/other && flai doc save design/a.md < /tmp/a.md":                           "the line runs in /srv/other, which is no folder of this project",
		"flai adr new 'A decision' --body-stdin --commit < /tmp/a.md":                      "give --autocommit to commit on the main branch",
		"flai adr new 'A decision' --commit=true":                                          "give --autocommit to commit on the main branch",
		"flai adr accept 7 --story S-0007":                                                 "--story writes in a story's worktree",
		"flai adr topics 7 cli --config /tmp/c.json":                                       "--config has flai read another host configuration",
		"flai adr new \"cost $X\"":                                                         "write it without a $",
		"flai adr new a*":                                                                  "give it whole in one pair of quotes",
		"flai adr accept {7,8}":                                                            "give it whole in one pair of quotes",
		"f=--commit; false && f=--json; flai adr new x --autocommit $f":                    whole + ", as one a variable, a wrapper, or a script gives words to; write it as flai adr new",
		"flai doc save design/a.md --no-commit < /tmp/a.md":                                "--no-commit leaves the document on the main checkout uncommitted",
		"flai adr new x --body-stdin < /tmp/a.md":                                          "give --autocommit",
		"flai adr accept 7 --autocommit=false":                                             "give --autocommit",
		"FLAI_STORY=S-0007 flai adr new x":                                                 "the line names FLAI_STORY",
		"flai adr accept 7 --trailer --autocommit":                                         "give --autocommit",
		"flai adr new x --trailer --print-body":                                            "give --autocommit",
		// the command another program runs has words the line does not show
		"flai doc save design/a.md < /tmp/a.md; xargs -a /tmp/t -I design/a.md flai doc save design/a.md < /tmp/a.md":         whole,
		"flai doc save design/a.md < /tmp/a.md; xargs -a /tmp/t scripts/flai.sh doc save design/a.md":                         whole,
		"scripts/flai.sh doc save design/a.md < /tmp/a.md; echo --story S-0007 | xargs flai doc save design/a.md":             whole,
		"flai adr accept 7 --autocommit; echo --commit | xargs flai adr accept 7 --autocommit":                                whole,
		"flai doc save design/a.md < /tmp/a.md; sh -c 'xargs -a /tmp/t -I design/a.md flai doc save design/a.md < /tmp/a.md'": whole,
		"flai doc save design/a.md < /tmp/a.md; xargs -a /tmp/t -I design/a.md sh -c 'flai doc save design/a.md < /tmp/a.md'": whole,
		"flai doc save design/a.md < /tmp/a.md; x=flai; xargs -a /tmp/t -I design/a.md $x doc save design/a.md < /tmp/a.md":   whole,
		"flai doc save design/a.md < /tmp/a.md; x=flai; timeout 9 $x doc save design/a.md < /tmp/a.md":                        whole,
		"flai doc save design/a.md < /tmp/a.md; bash -c 'true && flai doc save design/a.md < /tmp/a.md'":                      whole,
		"flai doc save design/a.md < /tmp/a.md; find . -exec flai doc save design/a.md \\;":                                   whole,
	} {
		for name, g := range map[string]Guard{"on": assisting(manifest.Permissions{EditDocuments: true}), "off": assisting(manifest.Permissions{})} {
			if v := assistantRuns(g, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) || strings.Contains(v.Reason, editDocuments) {
				t.Errorf("%s with edit_documents %s: %+v, want %q", line, name, v, want)
			}
		}
	}
	// every other permission opens none of it
	all := assisting(manifest.Permissions{}, manifest.AssistantPermissions...)
	for _, line := range []string{
		"flai doc save design/workflows/roles/assistant.md < /tmp/a.md", "flai doc save README.md < /tmp/a.md", "flai adr index",
		"ln -s ../workflows design/system/w && flai doc save design/system/w/roles/assistant.md < /tmp/a.md", "cp -r /tmp/x design/x; flai doc save design/x/a.md < /tmp/a.md",
		". /tmp/seed.sh; flai doc save design/a.md < /tmp/a.md", "bash /tmp/gone.sh; flai doc save design/a.md < /tmp/a.md",
	} {
		if v := assistantRuns(all, line); v.Outcome != Deny || v.Needs != "" {
			t.Errorf("%s with every permission: %+v", line, v)
		}
	}
	without := slices.DeleteFunc(slices.Clone(manifest.AssistantPermissions), func(p string) bool { return p == manifest.PermitEditDocuments })
	if v := assistantRuns(assisting(manifest.Permissions{}, without...), savesOverview); v.Outcome != Deny || v.Needs != editDocuments {
		t.Errorf("a save with every permission but edit_documents: %+v", v)
	}
}

// S-1131: a save is judged by where its links lead, whether the file, or the
// folder it is made in, is there or not.
func TestTheAssistantsSavesFollowLinks(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	for _, dir := range []string{"design/workflows/roles", "design/workflows/formulas", "design/system", "docs", "wip/threads", ".claude"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"design/workflows/board.md", "design/system/overview.md", "design/workflows/roles/assistant.md"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for link, to := range map[string]string{
		"design/system/flows": "../workflows", "design/system/board.md": "../workflows/board.md", "docs/roles": filepath.Join(root, "design/workflows/roles"),
		"design/system/gone.md": "../workflows/formulas/gone.md", "docs/threads": "../wip/threads", "docs/out": other, "docs/harness": "../.claude",
		"design/loop": "loop", "docs/system": "../design/system", "design/system/same.md": "overview.md", "docs/root": "..",
	} {
		if err := os.Symlink(to, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	on := assisting(manifest.Permissions{EditDocuments: true})
	on.Root = root
	on.GitDir = func(string) (string, error) { return root + "/.git", nil }
	for file, want := range map[string]string{
		"design/system/flows/roles/assistant.md":     "which leads to design/workflows/roles/assistant.md, is under design/workflows/",
		"design/system/flows/new/a.md":               "is under design/workflows/",
		"design/system/board.md":                     "which leads to design/workflows/board.md",
		"design/system/gone.md":                      "which leads to design/workflows/formulas/gone.md",
		"docs/roles/planner.md":                      "is under design/workflows/",
		"docs/root/design/workflows/board.md":        "is under design/workflows/",
		"docs/threads/TH-0001.md":                    "is under wip/",
		"docs/root/system-flow.md":                   "is under neither",
		"docs/harness/a.md":                          "which are the operator's",
		"docs/out/a.md":                              "which leads to " + filepath.Join(resolved(other), "a.md") + ", is under neither",
		"design/loop/a.md":                           "the links of design/loop/a.md cannot be followed",
		"design/system/overview.md":                  "",
		"design/system/same.md":                      "",
		"docs/system/new/deep/a.md":                  "",
		"design/system/flows/../overview.md":         "",
		"docs/root/../../design/system/../system/b.": "",
	} {
		v := assistantRuns(on, "flai doc save "+file+" < /tmp/new.md")
		if want == "" && v.Outcome != Allow || want != "" && (v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want)) {
			t.Errorf("%s: %+v, want %q", file, v, want)
		}
	}
	// a role file's folder that is itself a link holds what it leads to
	if err := os.RemoveAll(filepath.Join(root, "design/workflows")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs/flows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../docs/flows", filepath.Join(root, "design/workflows")); err != nil {
		t.Fatal(err)
	}
	if v := assistantRuns(on, "flai doc save docs/flows/board.md < /tmp/new.md"); v.Outcome != Deny || !strings.Contains(v.Reason, "only a story changes them") {
		t.Errorf("where design/workflows leads: %+v", v)
	}
	// a session that stands in a folder of the project writes from its root
	on.Dir = filepath.Join(root, "design")
	if v := assistantRuns(on, savesOverview); v.Outcome != Deny || !strings.Contains(v.Reason, "begins with cd "+root+" &&") {
		t.Errorf("in design/: %+v", v)
	}
	if v := assistantRuns(on, "cd "+root+" && "+savesOverview); v.Outcome != Allow {
		t.Errorf("from design/ to the root: %s", v.Reason)
	}
}

// S-1131: with no project read, or one that is a story's worktree, the
// assistant saves nothing, even while it is allowed for the message, and a
// role file from before the permission grants nothing and names no setting.
func TestTheAssistantSavesNothingWithoutItsProjectOrItsRoleFile(t *testing.T) {
	change := func(f func(*Guard)) Guard {
		g := assisting(manifest.Permissions{EditDocuments: true}, manifest.PermitEditDocuments)
		f(&g)
		return g
	}
	file, ok := roles.BaselineFor("design", RoleAssist)
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	file.Permissions = slices.DeleteFunc(slices.Clone(file.Permissions), func(p roles.Permission) bool { return p.Setting == editDocuments })
	for name, c := range map[string]struct {
		g    Guard
		want string
	}{
		"no project":       {change(func(g *Guard) { g.Root, g.Design, g.Docs, g.Wip = "", "", "", "" }), "the guard cannot read this project"},
		"no docs folder":   {change(func(g *Guard) { g.Docs = "" }), "the guard cannot read this project"},
		"no design folder": {change(func(g *Guard) { g.Design = "" }), "the guard cannot read this project"},
		"a worktree":       {change(func(g *Guard) { g.Worktree = true }), "is a story's worktree"},
		"an old role file": {change(func(g *Guard) { g.RoleFile = &file }), noSuchCall},
		"no role file":     {change(func(g *Guard) { g.RoleProblem = "x does not parse" }), "x does not parse"},
	} {
		for _, line := range []string{savesOverview, "flai file save design/a.json < /tmp/a.json", "flai adr accept 7 --autocommit"} {
			if v := assistantRuns(c.g, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, c.want) || strings.Contains(v.Reason, "edit_documents") {
				t.Errorf("%s: %s: %+v, want %q", name, line, v, c.want)
			}
		}
	}
}

// S-1131: edit_documents opens the assistant's saves alone: its file tools,
// its shell's writes, and its commits are refused as before, and so are the
// saves of every other role and of a sub-agent, which still records an ADR.
func TestEditDocumentsOpensNothingElse(t *testing.T) {
	on := assisting(manifest.Permissions{EditDocuments: true}, manifest.PermitEditDocuments)
	for _, c := range []Call{
		{Kind: FileWrite, Name: "Edit", Path: "design/system/overview.md"}, {Kind: FileWrite, Name: "Write", Path: "docs/users/new.md"},
		{Kind: Shell, Command: "echo x > design/system/overview.md"}, {Kind: Shell, Command: "cp /tmp/new.md docs/users/new.md"}, {Kind: Shell, Command: "sed -i s/a/b/ docs/a.md"},
		{Kind: Shell, Command: "git commit -am x"}, {Kind: Shell, Command: "flai adr index"}, {Kind: Shell, Command: "flai hostapi doc.save '{}'"},
		{Kind: Shell, Command: savesOverview + " && git commit -am x"}, {Kind: Shell, Command: savesOverview + "; echo x > docs/a.md"},
	} {
		c.Role = RoleAssist
		if v := Decide(on, c); v.Outcome != Deny {
			t.Errorf("%s %s%s passes", c.Name, c.Command, c.Path)
		}
	}
	for _, line := range []string{savesOverview, "flai file save design/a.json < /tmp/a.json"} {
		for _, role := range []string{RoleAssist, ""} {
			if v := Decide(on, Call{Role: role, Subagent: true, Agent: "general-purpose", Kind: Shell, Command: line}); v.Outcome != Deny || !strings.Contains(v.Reason, "ADR-0060") {
				t.Errorf("a sub-agent in role %q: %s: %+v", role, line, v)
			}
		}
		for _, role := range []string{RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate, RoleMerge} {
			other := on
			other.Role = role
			if v := Decide(other, Call{Role: role, Kind: Shell, Command: line}); v.Outcome != Deny {
				t.Errorf("%s: %s passes", role, line)
			}
		}
	}
	if v := Decide(on, Call{Role: RolePlan, Kind: Shell, Command: "flai adr accept 7"}); v.Outcome != Deny {
		t.Error("the planner accepts an ADR")
	}
	if v := Decide(on, Call{Subagent: true, Agent: "task", Kind: Shell, Command: "flai adr new x"}); v.Outcome != Allow {
		t.Errorf("a sub-agent's ADR: %s", v.Reason)
	}
}

// S-1131, ADR-0434: a role a project defines, whose file names the commands
// plainly, runs them as it did before the permission was there, with no
// setting, and one its file does not name it is refused.
func TestADefinedRoleWritesDocumentsItsFileNamesPlainly(t *testing.T) {
	g := reviewer(t, t.TempDir(), manifest.Permissions{})
	g.Commands = append(g.Commands, "file")
	r := *g.RoleFile
	r.Commands = append(slices.Clone(r.Commands), roles.Call{Call: "flai doc save"}, roles.Call{Call: "flai adr new"})
	g.RoleFile = &r
	for line, want := range map[string]Outcome{
		savesOverview: Allow, "flai doc save design/a.md --story S-0007 --hash abc < /tmp/a.md": Allow,
		"flai adr new 'A decision' --autocommit": Allow, "flai adr accept 7": Deny, "flai file save design/a.json < /tmp/a.json": Deny,
	} {
		if v := Decide(g, Call{Role: "review", Kind: Shell, Command: line}); v.Outcome != want || v.Needs != "" {
			t.Errorf("%s: %+v, want %v", line, v, want)
		}
	}
}

// S-1131, I-0585: every agent lints a document and reads a file with its
// hash, which write nothing.
func TestEveryAgentLintsADocumentAndShowsAFile(t *testing.T) {
	for _, line := range []string{"flai doc lint design/a.md --stdin --json < /tmp/a.md", "flai file show design/system/design-system.tokens.json --json"} {
		off := assisting(manifest.Permissions{})
		off.ReadScript = func(string) ([]byte, error) { return nil, fs.ErrNotExist }
		for _, role := range []string{RoleAssist, RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate, RoleMerge} {
			other := off
			other.Role = role
			for _, sub := range []bool{false, true} {
				if v := Decide(other, Call{Role: role, Subagent: sub, Agent: "verifier", Kind: Shell, Command: line}); v.Outcome != Allow {
					t.Errorf("%s, a sub-agent %v: %s: %s", role, sub, line, v.Reason)
				}
			}
		}
	}
}
