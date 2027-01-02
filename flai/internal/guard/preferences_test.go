package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
)

// recordPath is the record in a project whose design folder is design.
const recordPath = "design/system/" + preferences.File

// addLine and strikeLine are the two commands written plainly.
const (
	addLine    = `flai preference add "Ship what is built." --applies "At review." --thread TH-0001`
	strikeLine = "flai preference strike P-01"
)

// recordProject is a project's folder that holds its record, and a document
// beside it.
func recordProject(t *testing.T) string {
	t.Helper()
	root, _ := classProject(t, classManifest)
	put(t, filepath.Join(root, recordPath), "# Operator preferences\n")
	put(t, filepath.Join(root, "design/system/overview.md"), "# Overview\n")
	return root
}

// storysRecord is a story's agent's guard in the project at root, and its
// shell call of a line.
func storysRecord(root string) Guard {
	return Guard{Commands: append(slices.Clone(g.Commands), "file", "hostapi", "manifest", "preference"), Story: "S-0001", Served: true, Root: root, ReadFile: os.ReadFile}
}

func storysLine(line string) Call {
	return Call{Story: "S-0001", Kind: Shell, Name: "Bash", Command: line}
}

// S-1139, ADR-0433 §9: the record is the operator's. Each way to write it is
// refused every session flai serve starts and every sub-agent, whatever its
// role or permissions, naming whose it is and what to do instead, but the
// delegate's own flai preference add; each may list; and the operator's own
// session makes each change.
func TestTheRecordIsTheOperatorsToWrite(t *testing.T) {
	root := recordProject(t)
	file := filepath.Join(root, recordPath)
	calls := map[string]Call{
		"add":                  shellCall(addLine),
		"strike":               shellCall(strikeLine),
		"a document's save":    shellCall("flai doc save " + recordPath + " --hash x --message y < /tmp/x.md"),
		"a file's save":        shellCall("flai file save " + recordPath + " --hash x --message y < /tmp/x.md"),
		"a save in a worktree": shellCall("flai doc save " + recordPath + " --story S-0001 --hash x < /tmp/x.md"),
		"the host API":         shellCall(`flai hostapi doc.save '{"path":"x"}'`),
		"its other save":       shellCall("flai hostapi file.save < /tmp/x.json"),
		"its strike":           shellCall(`flai hostapi --timing preference.strike '{"id":"P-01"}'`),
		"an edit":              editCall(file, TextEdit{Old: "a", New: "b"}),
		"a whole write":        {Kind: FileWrite, Name: "Write", Path: file, Whole: true, Content: "x"},
		"a notebook's edit":    {Kind: FileWrite, Name: "NotebookEdit", Path: recordPath},
		"a shell's write":      shellCall("sed -i s/a/b/ " + recordPath),
	}
	delegates := 0
	for _, c := range classCallers(t, root) {
		c.guard.Commands = append(c.guard.Commands, "file", "preference")
		ask := c.ask
		if c.name == "delegate" {
			ask = "Add one with flai preference add"
		}
		for name, call := range calls {
			v := Decide(c.guard, c.makes(call))
			if c.name == "delegate" && name == "add" {
				if delegates++; v.Outcome != Allow {
					t.Errorf("the delegate's own add: %q", v.Reason)
				}
				continue
			}
			for _, want := range []string{c.who + " cannot ", operatorsPreferences, ask} {
				if v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) {
					t.Errorf("%s, %s: %+v, want %q", c.name, name, v, want)
				}
			}
			if logged := c.name == "orchestrator"; logged != (v.Call != "") {
				t.Errorf("%s, %s: logged as %q", c.name, name, v.Call)
			}
		}
		for _, line := range []string{"flai preference list", "flai preference list --all --json", "flai preference", "flai preference add --help"} {
			if v := Decide(c.guard, c.makes(shellCall(line))); v.Outcome != Allow {
				t.Errorf("%s: %s: %q", c.name, line, v.Reason)
			}
		}
	}
	if delegates != 1 {
		t.Errorf("the delegate is among the callers %d times, want once", delegates)
	}
	operator := Guard{Commands: append(slices.Clone(g.Commands), "file", "hostapi", "preference"), Root: root}
	for name, call := range calls {
		if v := Decide(operator, call); v.Outcome != Allow {
			t.Errorf("the operator's own session, %s: %q", name, v.Reason)
		}
	}
}

// S-1139, ADR-0433 §9: the delegate adds by its role file, in the main
// checkout's root and with the words of the command written out, and a file
// from before the command, or one that does not parse, lets it add none.
func TestTheDelegateAddsAsItsRoleFileSays(t *testing.T) {
	root := recordProject(t)
	own := delegating(root)
	own.Commands = append(own.Commands, "preference")
	for _, tc := range [][2]string{
		{addLine, ""},
		{"cd " + root + " && " + addLine, ""},
		{`scripts/flai.sh preference add 'Say "no" to $5 a run.' --applies="On spend." --thread TH-0001`, ""},
		{"cd /other && " + addLine, ownPreferences},
		{"FLAI_AGENT=alex " + addLine, delegateConfig},
		{`flai preference add "$(cat /tmp/x)" --applies x --thread TH-0001`, "substitutes a command's output"},
		{"flai preference add $RULE --applies x --thread TH-0001", "the shell may make other words of"},
		{"flai preference {add,strike} P-01", unreadPreference},
		{addLine + " && " + strikeLine, operatorsPreferences},
	} {
		v := Decide(own, delegateShell(tc[0]))
		if (tc[1] == "") != (v.Outcome == Allow) || !strings.Contains(v.Reason, tc[1]) {
			t.Errorf("%s: %+v, want %q", tc[0], v, tc[1])
		}
	}
	nowhere := own
	nowhere.Root = ""
	if v := Decide(nowhere, delegateShell(addLine)); v.Outcome != Deny || !strings.Contains(v.Reason, "say in your log what you would add") {
		t.Errorf("with no project: %+v", v)
	}
	older, broken := own, own
	older.RoleFile = builtInFile(t, "delegate", "  - flai preference add\n", "")
	broken.RoleProblem = "design/workflows/roles/delegate.md does not parse; run flai check"
	for want, gd := range map[string]Guard{noSuchCall: older, "does not parse; run flai check": broken} {
		if v := Decide(gd, delegateShell(addLine)); v.Outcome != Deny || !strings.Contains(v.Reason, want) {
			t.Errorf("want %q: %+v", want, v)
		}
		if v := Decide(gd, delegateShell("flai preference list")); v.Outcome != Allow {
			t.Errorf("%q: the list: %q", want, v.Reason)
		}
	}
	sub := delegateShell(addLine)
	sub.Subagent, sub.Agent = true, "worker"
	if v := Decide(own, sub); v.Outcome != Deny || !strings.Contains(v.Reason, operatorsPreferences) {
		t.Errorf("the delegate's sub-agent: %+v", v)
	}
}

// S-1139: a write of the record is found wherever it stands on a line, in a
// script the line runs, behind a wrapper, and however the line names the file,
// and a word the shell makes is refused when the line names the record.
func TestAWriteOfTheRecordIsFoundHoweverTheLineGivesIt(t *testing.T) {
	root := recordProject(t)
	put(t, filepath.Join(root, ".git", "HEAD"), "x\n")
	if err := os.Symlink(filepath.Join("..", recordPath), filepath.Join(root, "design", "link.md")); err != nil {
		t.Skip("no symbolic links here")
	}
	if err := os.Symlink(filepath.Join(root, "design", "system"), filepath.Join(root, "sys")); err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(root, recordPath)
	sg := withScripts(storysRecord(root), map[string]string{
		"/w/add.sh": "#!/bin/sh\nflai board\n" + addLine + "\n", "/w/strike.sh": "#!/bin/sh\nflai hostapi preference.strike < /tmp/x\n", "/w/edit.sh": "#!/bin/sh\nsed -i s/a/b/ " + recordPath + "\n",
	})
	if err := os.Remove(filepath.Join(root, "design", "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(full, filepath.Join(root, "design", "link.md")); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		// flai's commands
		"flai board && " + addLine, "flai board; scripts/flai.sh --json preference strike P-01", "env FLAI_ROLE=decide FLAI_STARTED_BY=flai-serve " + addLine,
		"env -u FLAI_STARTED_BY -u FLAI_STORY timeout 5 " + strikeLine, "cd /tmp && ~/.flai/bin/" + strikeLine, "bash -c '" + strikeLine + "'", "bash <<EOF\n" + strikeLine + "\nEOF",
		"echo '" + strikeLine + "' | sh", "bash /w/add.sh", "source /w/add.sh", `x="$(` + strikeLine + `)"`, "if true; then " + strikeLine + "; fi",
		"v=strike; flai preference $v P-01", "flai preference $V P-01", "flai preference {strike,list} P-01", "c=preference; flai $c strike P-01", "flai $C add x --applies y",
		"$FLAI preference strike P-01", "$(which flai) preference strike P-01", "echo strike P-01 | xargs flai preference", "echo strike | xargs -I{} flai preference {} P-01", "echo P-01 | xargs flai preference strike",
		"echo strike | xargs -I list flai preference list P-01",
		"flai board; flai hostapi preference.strike '{}'", "env -u FLAI_STARTED_BY -u FLAI_STORY flai hostapi preference.strike", "bash /w/strike.sh",
		"$FLAI hostapi preference.strike '{}'", "$(which flai) hostapi --timing preference.strike", "flai $C preference.strike",
		// a document's save
		"flai doc save ./design/../" + recordPath + " < /tmp/x", "flai file save --message 'x y' " + recordPath, "flai doc save " + full, "flai doc --json save " + recordPath,
		"flai doc save $DOC < /tmp/x", "f=" + recordPath + "; flai doc save $f", "flai doc $S " + recordPath, "flai doc save design/system/operator-{preferences,x}.md",
		"echo " + recordPath + " | xargs flai doc save", "echo save | xargs -I{} flai doc {} " + recordPath, "flai doc save design/link.md", "cd design/system && flai doc save " + preferences.File,
		"flai hostapi --timing doc.save '{}'", "flai hostapi file.save < /tmp/x",
		// a shell's write
		"echo x > " + recordPath, "echo x >> " + full, "cat /tmp/x | tee -a " + recordPath, "sed -i s/a/b/ design/system/../system/" + preferences.File, "perl -pi -e s/a/b/ " + recordPath,
		"cp /tmp/x " + recordPath, "cp /tmp/" + preferences.File + " design/system/", "mv /tmp/" + preferences.File + " design/system", "mv " + recordPath + " /tmp/x", "rm " + recordPath, "rm -f design/system/*.md",
		"rm -rf design/system", "rm -rf design", "mv design/system /tmp/x", "truncate -s0 " + recordPath, "dd if=/dev/null of=" + recordPath, "patch " + recordPath + " < /tmp/p",
		"sed -i s/a/b/ design/system/*.md", "sed -i s/a/b/ design/system/operator-*.md", "sed -i s/a/b/ design/*/*.md", "sed -i s/a/b/ */system/*.md", "sed -i s/a/b/ */*/*.md", "sed -i s/a/b/ **/*.md", "sed -i s/a/b/ design/s[xy]stem/*.md", "sed -i s/a/b/ " + root + "/d?sign/sys*/*.md", "rm s*s/*", "cd $D && sed -i s/a/b/ design/*/*.md", "cp /tmp/" + preferences.File + " design/sys*/",
		"rm -rf design/sys*", "rm -rf des*", "rm -fR */", "rm --recursive design/sys*", "rm $F design/system", "cd design && rm -rf sys*", "cd /tmp && rm -rf " + root + "/des*", "rm -rf design/{system,x}", "sed -i s/a/b/ design/{system,x}/" + preferences.File, "sed -i s/a/b/ DESIGN/System/Operator-Preferences.md",
		"echo x > design/link.md", "echo x > sys/" + preferences.File, "ln -s " + full + " /tmp/l && echo x > /tmp/l",
		"cd design && sed -i s/a/b/ system/" + preferences.File, "cd design/system && sed -i s/a/b/ " + preferences.File, "cd design/system && rm *.md", "cd $D && rm " + preferences.File, "pushd design/system; echo x > ./" + preferences.File,
		"(cd design/system; echo x > " + preferences.File + ")", "bash -c 'cd design/system && echo x > " + preferences.File + "'",
		"f=" + recordPath + "; echo x > $f", "for f in " + recordPath + "; do sed -i s/a/b/ $f; done", `for f in design/system/*.md; do sed -i s/a/b/ "$f"; done`, `F=` + recordPath + ` && cat /tmp/x > "${F}"`,
		"bash /w/edit.sh", "timeout 5 env X=1 sed -i s/a/b/ " + recordPath, "find design/system -name '*.md' -exec sed -i s/a/b/ {} +", "find design -name 'operator-*' -delete", "ls design/system/*.md | xargs sed -i s/a/b/",
		"grep -rl x design/system | xargs sed -i s/x/y/", "echo " + recordPath + " | xargs rm",
		"git checkout main -- " + recordPath, "git rm -q " + recordPath, "git mv " + recordPath + " x.md", "git restore --source main design/system", "git checkout main -- design/system",
		"git apply <<'EOF'\n--- a/" + recordPath + "\n+++ b/" + recordPath + "\n@@ -1 +1 @@\n-a\n+b\nEOF", "patch -p1 <<'EOF'\n--- a/" + recordPath + "\n+++ b/" + recordPath + "\n@@ -1 +1 @@\n-a\n+b\nEOF",
		"python3 -c \"open('" + recordPath + "','w').write('x')\"", "python3 - <<'EOF'\np='" + recordPath + "'\nopen(p,'w').write('x')\nEOF",
	} {
		v := Decide(sg, storysLine(line))
		if v.Outcome != Deny || !strings.Contains(v.Reason, operatorsPreferences) || strings.ContainsAny(v.Reason, marks) {
			t.Errorf("%s: %+v", line, v)
		}
	}
}

// S-1139: a story's agent reads the record, and writes every other document of
// its folder and everything else as before, a line that only speaks of the
// record among them.
func TestAStorysAgentWritesEveryOtherDocument(t *testing.T) {
	root := recordProject(t)
	scratch := t.TempDir() // a project in no checkout, and not the session's
	put(t, filepath.Join(scratch, manifest.File), classManifest)
	put(t, filepath.Join(scratch, recordPath), "# Operator preferences\n")
	sg := withScripts(storysRecord(root), nil)
	for _, line := range []string{
		"cat " + recordPath, "grep -n x " + recordPath + " > /tmp/found", "sed -n 1,9p " + recordPath + " | tee /tmp/part", "cp " + recordPath + " /tmp/copy.md", "diff " + recordPath + " /tmp/copy.md",
		"flai doc show " + recordPath, "flai doc lint " + recordPath + " < /tmp/x", "flai file show " + recordPath, "flai hostapi doc.get '{\"path\":\"" + recordPath + "\"}'",
		"flai doc save design/system/overview.md --message \"say where $X is\" < /tmp/x", "flai file save design/system/*.json", "ls docs/*.md | xargs -n1 flai doc lint", "flai doc save --help",
		"sed -i s/a/b/ design/system/overview.md", "echo x > design/system/operator.md", "rm design/system/overview.md", "cp /tmp/x.md design/system/", "mv design/x.md design/system/", "sed -i s/a/b/ design/system/o[uv]*.md",
		"cd design/system && sed -i s/a/b/ overview.md", "echo x > $OUT", "for f in docs/*.md; do sed -i s/a/b/ $f; done", "find design -name '*.tmp' -delete", "find design/system -name 'over*' -exec sed -i s/a/b/ {} +",
		"grep -rl x docs | xargs sed -i s/x/y/", "find . -name '*.go' | xargs gofmt -w", "gofmt -w .", "rm -rf bin/x", "sed -i s/a/b/ docs/*/*.md", "sed -i s/a/b/ flai/internal/*/*.md", "rm x/*/*", "rm -rf docs/*", "cd " + scratch + "/docs && rm -rf *", "cd docs && rm -rf ./* && cd ..", "cd $(mktemp -d) && rm -rf *", "rm -f *", "rm design/*", "rm -f design/*.tmp", "mv docs/* /tmp/", "cp /tmp/" + preferences.File + " docs/*/", "make build", "go test ./...", "ls | xargs -I{} cp {} /tmp/",
		"cat > docs/x.md <<'EOF'\nSee `" + recordPath + "`, which flai preference add and strike write.\nEOF",
		"git commit -m 'feat: flai preference strike writes " + recordPath + "'", "git add " + recordPath, "git diff main -- " + recordPath, "git checkout main -- docs/x.md", "git checkout -b design", "git checkout design", "git mv design/x.md design/system/",
		"grep -rn 'flai preference add' docs", "ls | xargs grep preference flai", "find . -name preferences.go | xargs grep strike",
		"python3 - <<'EOF'\np='docs/x.md'\nopen(p,'w').write('the record, " + recordPath + ", is theirs')\nEOF", "python3 -c \"print(open('" + recordPath + "').read())\"",
		"cd " + scratch + " && ls", "echo x > " + filepath.Join(scratch, recordPath),
	} {
		if v := Decide(sg, storysLine(line)); v.Outcome != Allow {
			t.Errorf("%s: %q", line, v.Reason)
		}
	}
	for _, file := range []string{"design/system/overview.md", "design/system/operator-preferences.txt", "design/operator-preferences.md", filepath.Join(scratch, recordPath), ""} {
		call := editCall(file, TextEdit{Old: "a", New: "see " + recordPath})
		call.Story = "S-0001"
		if v := Decide(sg, call); v.Outcome != Allow {
			t.Errorf("an edit of %q: %q", file, v.Reason)
		}
	}
}

// S-1139: an edit's path decides: in the main checkout and in a story's
// worktree, relative, in full, with .., in another case, or through a link, in
// a design folder of another name, where the record is not there yet, and
// beside a manifest that does not read or is not there.
func TestTheRecordIsFoundWhereverTheEditNamesIt(t *testing.T) {
	for _, text := range []string{classManifest, "layout: [", ""} {
		root, _ := classProject(t, text)
		worktree := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
		put(t, filepath.Join(root, ".git", "HEAD"), "x\n")
		put(t, filepath.Join(worktree, ".git"), "gitdir: x\n")
		if err := os.Symlink(filepath.Join(root, recordPath), filepath.Join(root, "link.md")); err != nil {
			t.Skip("no symbolic links here")
		}
		for _, tc := range [][2]string{
			{root, recordPath}, {root, filepath.Join(root, recordPath)}, {root, "docs/../" + recordPath}, {root, "link.md"}, {root, "Design/System/Operator-Preferences.md"},
			{root, "plans/system/" + preferences.File}, {root, "docs/design/system/" + preferences.File},
			{worktree, recordPath}, {worktree, filepath.Join(worktree, recordPath)}, {worktree, "../../../" + recordPath}, {root, filepath.Join(worktree, recordPath)},
			{filepath.Join(root, "design", "system"), preferences.File}, {"", recordPath},
		} {
			sg := storysRecord(root)
			if sg.Dir = tc[0]; tc[0] == "" {
				sg.Root = ""
			}
			for _, call := range []Call{
				{Story: "S-0001", Kind: FileWrite, Name: "Write", Path: tc[1], Whole: true, Content: "x"},
				{Story: "S-0001", Kind: FileWrite, Name: "apply_patch", Path: "design/x.md", From: tc[1]},
				storysLine("echo x > " + tc[1]), storysLine("flai doc save " + tc[1] + " < /tmp/x"),
			} {
				if v := Decide(sg, call); v.Outcome != Deny || !strings.Contains(v.Reason, operatorsPreferences) {
					t.Errorf("%s from %s: %s %s: %+v", tc[1], tc[0], call.Name, call.Command, v)
				}
			}
		}
	}
}

// S-1139: on both harnesses the hook's own input is refused in the same words,
// whichever tool makes the edit.
func TestBothHarnessesRefuseAnEditOfTheRecord(t *testing.T) {
	root := recordProject(t)
	file := filepath.Join(root, recordPath)
	input := func(v map[string]any) string { b, _ := json.Marshal(v); return string(b) }
	patch := func(text string) string {
		return input(map[string]any{"tool": "apply_patch", "sessionID": "s", "args": map[string]any{"patchText": "*** Begin Patch\n" + text + "*** End Patch"}, "session": map[string]string{"id": "s"}})
	}
	for _, tc := range [][2]string{
		{ClaudeCode, input(map[string]any{"tool_name": "Edit", "tool_input": map[string]any{"file_path": file, "old_string": "a", "new_string": "b"}})},
		{ClaudeCode, input(map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": file, "content": "x"}})},
		{ClaudeCode, input(map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": strikeLine}})},
		{OpenCode, input(map[string]any{"tool": "edit", "args": map[string]any{"filePath": file, "oldString": "a", "newString": "b"}})},
		{OpenCode, input(map[string]any{"tool": "write", "args": map[string]any{"filePath": recordPath, "content": "x"}})},
		{OpenCode, input(map[string]any{"tool": "bash", "args": map[string]any{"command": strikeLine}})},
		{OpenCode, patch("*** Update File: docs/x.md\n@@\n-a\n+b\n*** Delete File: " + recordPath + "\n")},
		{OpenCode, patch("*** Update File: " + recordPath + "\n*** Move to: x.md\n")},
		{OpenCode, patch("*** Add File: " + recordPath + "\n+x\n")},
	} {
		sg := storysRecord(root)
		r, _ := ReaderFor(tc[0])
		h, err := r.Read([]byte(tc[1]), sg)
		if err != nil {
			t.Fatalf("%s: %v", tc[1], err)
		}
		calls := h.Calls()
		for i := range calls {
			calls[i].Story = "S-0001"
		}
		v := DecideAll(sg, calls)
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the story's agent cannot ") || !strings.HasSuffix(v.Reason, "; "+operatorsPreferences+". "+askForPreference) {
			t.Errorf("%s: %+v", tc[1], v)
		}
	}
}
