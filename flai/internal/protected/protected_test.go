package protected

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// every returns what of every harness's list, harness by harness.
func every(what func(List) []string) []string {
	var out []string
	for _, h := range Harnesses() {
		out = append(out, what(For(h))...)
	}
	return out
}

func TestPathMatchesEveryProtectedFolderAtTheTopAndNested(t *testing.T) {
	for _, f := range every(func(l List) []string { return l.Folders }) {
		for _, p := range []string{f + "/x", f + "/a/b.json", "template/root/" + f + "/x.md"} {
			if !Path(p) {
				t.Errorf("Path(%q) = false, want true: %s is a protected folder", p, f)
			}
		}
	}
	for _, p := range []string{".claude/agents/x.md", "template/root/.claude/agents/x.md", ".config/git/config", "home/.config/git/ignore"} {
		if !Path(p) {
			t.Errorf("Path(%q) = false, want true", p)
		}
	}
}

func TestPathMatchesEveryProtectedFileAtTheTopAndNested(t *testing.T) {
	for _, f := range every(func(l List) []string { return l.Files }) {
		for _, p := range []string{f, "template/root/" + f, "a/b/" + f} {
			if !Path(p) {
				t.Errorf("Path(%q) = false, want true: %s is a protected file", p, f)
			}
		}
	}
}

func TestPathLeavesOrdinaryPaths(t *testing.T) {
	for _, p := range []string{
		"", ".", "flai/main.go", "docs/x.md", ".claudeignore", "my.mcp.json", ".mcp.json.bak",
		".config/other", ".config/gitx/config", "git/.config", "git/.config/x", ".config/git",
		".claude", ".vscode", "flai/claude/settings.json", "vscode/settings.json",
	} {
		if Path(p) {
			t.Errorf("Path(%q) = true, want false", p)
		}
	}
}

func TestGitFindsAGitFolderOrFile(t *testing.T) {
	for p, want := range map[string]bool{
		".git": true, ".git/config": true, "sub/.git": true, "sub/.git/hooks/pre-commit": true,
		".gitignore": false, ".github/workflows/x.yml": false, "flai/main.go": false, "": false,
	} {
		if Git(p) != want {
			t.Errorf("Git(%q) = %v, want %v", p, !want, want)
		}
		if want && !Path(p) {
			t.Errorf("Path(%q) = false: a .git path is protected", p)
		}
	}
}

func TestPathMatchesTheContainerPathsFromTheRootOnly(t *testing.T) {
	for _, p := range []string{
		"flai/images/bedrock/Dockerfile", "flai/images/claude-code/Dockerfile", "flai/images/x",
		"scripts/agent-image.sh", "scripts/agent-container.sh", "./scripts/agent-image.sh", "flai//images/a",
		filepath.Join("flai", "images", "claude-code", "Dockerfile"), filepath.Join("scripts", "agent-container.sh"),
	} {
		if !Path(p) {
			t.Errorf("Path(%q) = false, want true: the container harness protects it", p)
		}
	}
	for _, p := range []string{
		"flai/images", "flai/imagesx/a", "flai/image/Dockerfile", "images/Dockerfile", "flai/x/images/Dockerfile",
		"scripts/agent-image.sh.bak", "scripts/other.sh", "scripts", "agent-image.sh", "scripts/agent-image.sh/x",
		"foo/scripts/agent-image.sh", "template/root/flai/images/bedrock/Dockerfile", "foo/flai/images/x",
		"/home/a/flai/images/x", "/home/a/scripts/agent-container.sh",
	} {
		if Path(p) {
			t.Errorf("Path(%q) = true, want false: it is not one of the container harness's paths from the root", p)
		}
	}
}

func TestPathTakesEitherSeparator(t *testing.T) {
	for _, p := range []string{filepath.Join("template", "root", ".mcp.json"), filepath.Join(".claude", "settings.json"), "./.vscode/settings.json", "a//.idea/x"} {
		if !Path(p) {
			t.Errorf("Path(%q) = false, want true", p)
		}
	}
}

func TestChangedKeepsTheProtectedInOrder(t *testing.T) {
	in := []string{"flai/main.go", ".mcp.json", "docs/x.md", "flai/images/bedrock/Dockerfile", "template/root/.claude/settings.json", ".claudeignore", "scripts/agent-image.sh", ".vscode/settings.json", "scripts/flai.sh"}
	want := []string{".mcp.json", "flai/images/bedrock/Dockerfile", "template/root/.claude/settings.json", "scripts/agent-image.sh", ".vscode/settings.json"}
	if got := Changed(in); !slices.Equal(got, want) {
		t.Errorf("Changed = %q, want %q", got, want)
	}
	if got := Changed([]string{"flai/main.go"}); got != nil {
		t.Errorf("Changed of no protected path = %q, want nil", got)
	}
}

// claudeCodeFolders and claudeCodeFiles are Claude Code's list as its
// documentation states it (ADR-0106).
var (
	claudeCodeFolders = []string{".git", ".config/git", ".vscode", ".idea", ".husky", ".cargo", ".devcontainer", ".yarn", ".mvn", ".claude"}
	claudeCodeFiles   = []string{
		".gitconfig", ".gitmodules",
		".bashrc", ".bash_profile", ".bash_login", ".bash_aliases", ".bash_logout", ".zshrc", ".zprofile", ".zshenv", ".zlogin", ".zlogout", ".profile", ".envrc",
		".npmrc", ".yarnrc", ".yarnrc.yml", ".pnp.cjs", ".pnp.loader.mjs", ".pnpmfile.cjs", "bunfig.toml", ".bunfig.toml",
		".bazelrc", ".bazelversion", ".bazeliskrc",
		".pre-commit-config.yaml", "lefthook.yml", "lefthook.yaml", ".lefthook.yml", ".lefthook.yaml",
		"gradle-wrapper.properties", "maven-wrapper.properties",
		".devcontainer.json",
		".ripgreprc", "pyrightconfig.json",
		".mcp.json", ".claude.json",
	}
)

func TestForPinsClaudeCodesList(t *testing.T) {
	l := For("claude-code")
	if !slices.Equal(l.Folders, claudeCodeFolders) {
		t.Errorf("For(claude-code).Folders = %q, want %q", l.Folders, claudeCodeFolders)
	}
	if !slices.Equal(l.Files, claudeCodeFiles) {
		t.Errorf("For(claude-code).Files = %q, want %q", l.Files, claudeCodeFiles)
	}
}

func TestForPinsOpenCodesListAsClaudeCodesPlusItsOwnFiles(t *testing.T) {
	l := For("opencode")
	folders := append(slices.Clone(claudeCodeFolders), ".opencode")
	files := append(slices.Clone(claudeCodeFiles), "opencode.json", "opencode.jsonc", "AGENTS.md")
	if !slices.Equal(l.Folders, folders) {
		t.Errorf("For(opencode).Folders = %q, want %q", l.Folders, folders)
	}
	if !slices.Equal(l.Files, files) {
		t.Errorf("For(opencode).Files = %q, want %q", l.Files, files)
	}
	if len(l.RootFolders) != 0 || len(l.RootFiles) != 0 {
		t.Errorf("For(opencode) = %+v, want no root folders or files", l)
	}
}

func TestPathProtectsOpenCodesOwnFiles(t *testing.T) {
	for _, p := range []string{
		".opencode/agents/explorer.md", ".opencode/plugins/flai.ts", "template/root/.opencode/opencode.json",
		"opencode.json", "opencode.jsonc", "sub/opencode.json", "AGENTS.md", "template/root/AGENTS.md", "flai/AGENTS.md",
	} {
		if !Path(p) {
			t.Errorf("Path(%q) = false, want true: OpenCode's list protects it", p)
		}
	}
	for _, p := range []string{".opencode", "opencode.json.bak", "my-opencode.json", "AGENTS.md.orig", "docs/AGENTS.txt", "opencode/x.ts"} {
		if Path(p) {
			t.Errorf("Path(%q) = true, want false: it is in no harness's list", p)
		}
	}
}

func TestForPinsTheContainersList(t *testing.T) {
	l := For("container")
	if len(l.Folders) != 0 || len(l.Files) != 0 {
		t.Errorf("For(container) = %+v, want no folders or files by name", l)
	}
	if want := []string{"flai/images"}; !slices.Equal(l.RootFolders, want) {
		t.Errorf("For(container).RootFolders = %q, want %q", l.RootFolders, want)
	}
	if want := []string{"scripts/agent-image.sh", "scripts/agent-container.sh"}; !slices.Equal(l.RootFiles, want) {
		t.Errorf("For(container).RootFiles = %q, want %q", l.RootFiles, want)
	}
}

func TestForReturnsACopy(t *testing.T) {
	o := For(OpenCode)
	o.Folders[0], o.Files[len(o.Files)-1] = "x", "y"
	if again := For(OpenCode); again.Folders[0] != ".git" || again.Files[len(again.Files)-1] != "AGENTS.md" {
		t.Errorf("For(%s) after changing a copy = %q, %q: the copy changed the list", OpenCode, again.Folders[0], again.Files[len(again.Files)-1])
	}
	if again := For(ClaudeCode); len(again.Folders) != len(claudeCodeFolders) || len(again.Files) != len(claudeCodeFiles) {
		t.Errorf("For(%s) after changing OpenCode's copy = %+v: OpenCode's list shares Claude Code's", ClaudeCode, again)
	}
	l := For(ClaudeCode)
	l.Folders[0], l.Files[0] = "x", "y"
	if again := For(ClaudeCode); again.Folders[0] != ".git" || again.Files[0] != ".gitconfig" {
		t.Errorf("For(%s) after changing a copy = %q, %q: the copy changed the list", ClaudeCode, again.Folders[0], again.Files[0])
	}
	c := For(Container)
	c.RootFolders[0], c.RootFiles[0] = "x", "y"
	if again := For(Container); again.RootFolders[0] != "flai/images" || again.RootFiles[0] != "scripts/agent-image.sh" {
		t.Errorf("For(%s) after changing a copy = %q, %q: the copy changed the list", Container, again.RootFolders[0], again.RootFiles[0])
	}
}

func TestHarnessesAreClaudeCodeContainerAndOpenCode(t *testing.T) {
	if got := Harnesses(); !slices.Equal(got, []string{"claude-code", "container", "opencode"}) {
		t.Errorf("Harnesses() = %q, want [claude-code container opencode]", got)
	}
}

func TestForAnUnknownHarnessIsEmpty(t *testing.T) {
	if l := For("codex"); len(l.Folders) != 0 || len(l.Files) != 0 {
		t.Errorf("For(codex) = %+v, want an empty list", l)
	}
}

func TestPathAnswersForTheUnion(t *testing.T) {
	saved := lists
	t.Cleanup(func() { lists = saved })
	lists = map[string]List{
		ClaudeCode: saved[ClaudeCode],
		"other":    {Folders: []string{".other"}, Files: []string{"OTHER.md"}},
	}
	for _, p := range []string{".other/x", "a/.other/b.json", "OTHER.md", "sub/OTHER.md", ".claude/x.md", ".mcp.json"} {
		if !Path(p) {
			t.Errorf("Path(%q) = false, want true: it is in one harness's list", p)
		}
	}
	if got, want := Changed([]string{"flai/main.go", "OTHER.md", ".mcp.json"}), []string{"OTHER.md", ".mcp.json"}; !slices.Equal(got, want) {
		t.Errorf("Changed = %q, want %q", got, want)
	}
	if Path("flai/main.go") || Path(".other") {
		t.Errorf("Path of a path in no harness's list = true, want false")
	}
}

// ADR-0433 §7: a role's definition under each harness and its role file define
// it, wherever the worktree and the design folder are.
func TestDefinesRoleFindsTheDefinitionsAndTheRoleFile(t *testing.T) {
	for _, c := range []struct{ design, path string }{
		{"design", ".claude/agents/delegate.md"},
		{"design", ".claude/agents/strategic/delegate.md"},
		{"design", "./.claude//agents/x/../delegate.md"},
		{"design", ".Claude/Agents/Delegate.md"},
		{"design", "template/root/.claude/agents/delegate.md"},
		{"design", "/home/a b/.flai-cache/worktrees/S-0001/.claude/agents/delegate.md"},
		{"design", ".opencode/agents/delegate.md"},
		{"design", ".opencode/agent/delegate.md"},
		{"design", "opencode.json"},
		{"design", "opencode.jsonc"},
		{"design", roles.Dir("design") + "/delegate.md"},
		{"", "design/workflows/roles/delegate.md"},
		{"docs/plan", "docs/plan/workflows/roles/delegate.md"},
		{"./docs/plan/", "/w/S-0001/docs/plan/workflows/roles/delegate.md"},
		{".", "workflows/roles/delegate.md"},
	} {
		if got := DefinesRole("delegate", c.design, []string{c.path}); !slices.Equal(got, []string{c.path}) {
			t.Errorf("with the design folder %q, %q defines the delegate, and DefinesRole = %q", c.design, c.path, got)
		}
	}
}

func TestDefinesRoleLeavesOtherPathsAndKeepsTheOrder(t *testing.T) {
	others := []string{
		"", ".", "delegate.md", ".claude/delegate.md", ".claude/agents/planner.md", ".claude/agents/my-delegate.md", ".claude/agents/delegate.md.bak",
		".claude/agents/delegate.md/x.md", "claude/agents/delegate.md", ".claude/settings.json", ".mcp.json", "opencode.json.bak",
		"design/workflows/roles/planner.md", "design/workflows/delegate.md", "mydesign/workflows/roles/delegate.md", "workflows/roles/delegate.md",
	}
	if got := DefinesRole("delegate", "design", others); got != nil {
		t.Errorf("DefinesRole = %q, want nil", got)
	}
	if got := DefinesRole("delegate", "plan", []string{"design/workflows/roles/delegate.md"}); got != nil {
		t.Errorf("a role file outside the design folder defines no role: %q", got)
	}
	in := append([]string{"design/workflows/roles/delegate.md"}, append(others, ".claude/agents/delegate.md")...)
	if got, want := DefinesRole("delegate", "design", in), []string{in[0], in[len(in)-1]}; !slices.Equal(got, want) {
		t.Errorf("DefinesRole = %q, want %q", got, want)
	}
	if got := DefinesRole("planner", "design", others); !slices.Equal(got, []string{".claude/agents/planner.md", "design/workflows/roles/planner.md"}) {
		t.Errorf("the planner's: %q", got)
	}
}
