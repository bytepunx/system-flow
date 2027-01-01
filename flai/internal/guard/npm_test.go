package guard

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// S-0976: whatever its permissions, the assistant is refused each command of
// npm, pnpm, and yarn that takes back what is published or changes the
// operator's npm account, and npm version, in any form the managers take,
// through a wrapper or a script of its own line too; the refusal says what
// the command does and asks for no permission, since none allows it.
func TestTheAssistantNeverTakesBackAVersionOrChangesTheNpmAccount(t *testing.T) {
	off, all := assisting(manifest.Permissions{}), assisting(manifest.Permissions{}, manifest.AssistantPermissions...)
	const bumps = "commits and tags the version it writes, and no setting allows the assistant that; change the version in package.json"
	const logs = "login in npm's configuration"
	for line, want := range map[string]string{
		"npm unpublish x@1.0.0":                          takesBack,
		"npm unpublish --force x":                        takesBack,
		"npm unpub x":                                    takesBack,
		"npm --registry https://example.com unpublish x": takesBack,
		"npm --force unpublish x":                        takesBack,
		"npm -s --loglevel silent unpublish x":           takesBack,
		"npm -- unpublish x":                             takesBack,
		"npm deprecate x@1 'use 2'":                      takesBack,
		"npm dep x@1 y":                                  takesBack,
		"npm undeprecate x@1":                            takesBack,
		"npm dist-tag add x@1 latest":                    takesBack,
		"npm distTag rm x beta":                          takesBack,
		"npm dist-tags ls x":                             takesBack,
		"npm owner add a x":                              account,
		"npm author add a x":                             account,
		"npm access set status=public x":                 account,
		"npm team add o:t a":                             account,
		"npm org set o a admin":                          account,
		"npm trust github x":                             account,
		"npm profile set password":                       account,
		"npm token create":                               account,
		"npm login":                                      account,
		"npm adduser":                                    account,
		"npm add-user":                                   account,
		"npm addUser":                                    account,
		"npm logout":                                     account,
		"npm stage publish":                              "publishes in steps",
		"npm version patch":                              bumps,
		"npm verison 1.0.1":                              bumps, //nolint:misspell // npm takes it as version
		"npm vers patch":                                 bumps,
		"npm --prefix /srv/other version patch":          bumps,
		"npm --no-git-tag-version version patch":         bumps,
		"npm config set //registry.npmjs.org/:_authToken abc": logs,
		"npm set //registry.npmjs.org/:_authToken=abc":        logs,
		"pnpm unpublish x":                                     takesBack,
		"pnpm -C /srv/other deprecate x y":                     takesBack,
		"pnpm owner ls x":                                      account,
		"pnpm token list":                                      account,
		"pnpm login":                                           account,
		"pnpm adduser":                                         account,
		"pnpm version patch":                                   bumps,
		"pnpm recursive version patch":                         bumps,
		"pnpm -r --filter a version patch":                     bumps,
		"yarn unpublish x":                                     takesBack,
		"yarn tag add x@1 latest":                              takesBack,
		"yarn npm tag add x@1 latest":                          takesBack,
		"yarn deprecate x":                                     takesBack,
		"yarn owner add a x":                                   account,
		"yarn login":                                           account,
		"yarn token":                                           account,
		"yarn adduser":                                         account,
		"yarn npm login":                                       account,
		"yarn npm logout":                                      account,
		"yarn version --patch":                                 bumps,
		"yarn --cwd /srv/other version --patch":                bumps,
		"yarn workspace a version --patch":                     bumps,
		"yarn workspaces foreach --all version patch":          bumps,
		"yarn config set npmAuthToken abc":                     logs,
		"npx npm@10 unpublish x":                               takesBack,
		"corepack pnpm@9.1.0 unpublish x":                      takesBack,
		"/usr/bin/npm unpublish x":                             takesBack,
		"node /usr/lib/node_modules/npm/bin/npm-cli.js login":  account,
		"npm install left-pad; npm token create --read-only=0": account,
	} {
		for _, line := range []string{line, "cd /srv/other && sudo " + line, "bash -c \"" + line + "\""} {
			for name, g := range map[string]Guard{"on": all, "off": off} {
				if name == "off" && strings.Contains(line, "/bin/npm") {
					continue // named by its path it is a script file, which run_scripts holds
				}
				if v := assistantRuns(g, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) {
					t.Errorf("%s with the permissions %s: %+v, want %q", line, name, v, want)
				}
			}
		}
	}
	// after a publish that passes, and by a variable the line sets
	for _, line := range []string{"npm publish /srv/other --dry-run && npm unpublish x", "C=unpublish; npm $C x"} {
		if v := assistantRuns(all, line); v.Outcome != Deny || !strings.Contains(v.Reason, takesBack) {
			t.Errorf("%s: %+v", line, v)
		}
	}
	for _, line := range []string{"npm $(echo unpublish) x", "npm un$(echo publish) x", "npm -s `echo login`", "npm --prefix /srv/other \"$(echo login)\"", "npm $C x", "npm {unpublish,x}", "echo unpublish x | xargs npm", "yarn $C", "pnpm --silent $C"} {
		if v := assistantRuns(all, line); v.Outcome != Deny || !strings.Contains(v.Reason, "command is not a word the guard can read") {
			t.Errorf("%s: %+v", line, v)
		}
	}
}

// S-0976: the assistant publishes nothing from this project's main checkout,
// a folder of it, a story's worktree, wherever it stands, or a folder that
// holds them, with publish_packages on or off.
func TestTheAssistantNeverPublishesThisProjectsPackages(t *testing.T) {
	on, off := assisting(manifest.Permissions{PublishPackages: true}), assisting(manifest.Permissions{})
	for _, folder := range []string{"/srv/demo", "/srv/demo/", "/srv/demo/flaiover", "/srv/demo/.flai-cache/worktrees/S-0007", "/srv/other/../demo", "/srv/wt", "/srv/module", "/srv", "/"} {
		for _, manager := range []string{"npm", "pnpm", "yarn"} {
			for _, g := range []Guard{on, off} {
				if v := assistantRuns(g, manager+" publish "+folder); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "it publishes from this project's main checkout or a story's worktree") {
					t.Errorf("%s publish %s: %+v", manager, folder, v)
				}
			}
		}
	}
	setting := manifest.AssistantPermissionKey(manifest.PermitPublishPackages)
	for _, line := range []string{"npm publish", "pnpm publish --access public", "yarn publish --non-interactive"} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "with none it publishes the working directory, this project's") {
			t.Errorf("%s: %+v", line, v)
		}
		if v := assistantRuns(off, line); v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, "this project's") {
			t.Errorf("%s while publish_packages is off: %+v", line, v)
		}
	}
	for what, change := range map[string]func(*Guard){
		"where this project is":              func(g *Guard) { g.Root = "" },
		"which repository is this project's": func(g *Guard) { g.GitDir = func(string) (string, error) { return "", errors.New("no git") } },
	} {
		g := on
		change(&g)
		if v := assistantRuns(g, "npm publish /srv/other"); v.Outcome != Deny || !strings.Contains(v.Reason, "the guard cannot tell "+what) {
			t.Errorf("%s unknown: %+v", what, v)
		}
	}
}

// S-0976: a publish the guard cannot read whole is refused while
// publish_packages is on, saying the form that passes.
func TestTheAssistantsPublishesAreReadWhole(t *testing.T) {
	on := assisting(manifest.Permissions{PublishPackages: true})
	const which = "cannot tell what this publishes; write it as "
	for line, want := range map[string]string{
		"cd /srv/other && npm publish":                                 "it does not name one folder",
		"npm --prefix /srv/other publish":                              which + "npm publish <folder>",
		"npm publish --prefix /srv/other":                              "it may not give --prefix",
		"npm --silent publish /srv/other":                              which,
		"npm pub /srv/other":                                           which,
		"pnpm -r publish":                                              which + "pnpm publish <folder>",
		"pnpm --filter a publish":                                      which,
		"pnpm recursive publish":                                       which,
		"yarn workspace a publish":                                     which + "yarn publish <folder> --non-interactive",
		"yarn npm publish":                                             which + "npm publish <folder>",
		"yarn workspaces foreach -A npm publish":                       which,
		"npx npm@10 publish /srv/other":                                which,
		"sudo npm publish /srv/other":                                  which,
		"bash -c 'npm publish /srv/other'":                             which,
		"echo /srv/other | xargs npm publish":                          which,
		"A=1 npm publish /srv/other":                                   which,
		"npm publish .":                                                "give the folder's full path",
		"npm publish ../other":                                         "give the folder's full path",
		"npm publish ~/other":                                          "give the folder's full path",
		"npm publish left-pad@1.0.0":                                   "give the folder's full path",
		"npm publish https://example.com/x.tgz":                        "give the folder's full path",
		"npm publish git+ssh://git@example.com/o/x.git":                "give the folder's full path",
		"npm publish /srv/*":                                           "give the folder's full path",
		"npm publish $X":                                               "the shell may make another word of $X",
		"npm publish /srv/other/x.tgz":                                 "/srv/other/x.tgz is no folder",
		"npm publish /srv/other /srv/more":                             "it does not name one folder",
		"npm publish /srv/other --otp=123456":                          "it may not give --otp=123456",
		"npm publish /srv/other --registry https://example.com":        "it may not give --registry",
		"npm publish /srv/other --ignore-scripts":                      "it may not give --ignore-scripts",
		"npm publish /srv/other -w a":                                  "it may not give -w",
		"pnpm publish /srv/other --no-git-checks":                      "it may not give --no-git-checks",
		"yarn publish /srv/other --new-version 1.0.1":                  "it may not give --new-version",
		"yarn publish /srv/other --patch":                              "it may not give --patch",
		"yarn publish /srv/other --dry-run":                            "it may not give --dry-run",
		"npm_config_registry=https://x.example npm publish /srv/other": "the line names npm_config_registry",
		"export NPM_CONFIG_PREFIX=/x; npm publish /srv/other":          "the line names NPM_CONFIG_PREFIX",
		"NPM_TOKEN=x npm publish /srv/other":                           "the line names NPM_TOKEN",
		"NODE_OPTIONS=--require=/tmp/x npm publish /srv/other":         "the line names NODE_OPTIONS",
		"HOME=/tmp/h npm publish /srv/other":                           "the line names HOME=",
		"npm publish /srv/other --tag $(date +%s)":                     which,
		// S-1131: another program runs the same words, with more from its input
		"npm publish /srv/other; echo --force | xargs npm publish /srv/other":   "what this publishes",
		"npm publish /srv/other; sh -c 'xargs npm publish /srv/other < /tmp/t'": "what this publishes",
	} {
		if v := assistantRuns(on, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, want) {
			t.Errorf("%s: %+v, want %q", line, v, want)
		}
	}
}

// S-0976: no sub-agent of the assistant's publishes by its permission, and
// the rule reads npm for no other role, as before.
func TestNoOtherSessionPublishesPackagesByTheAssistantsPermission(t *testing.T) {
	on := assisting(manifest.Permissions{PublishPackages: true}, manifest.PermitPublishPackages)
	for _, line := range []string{"npm publish /srv/other", "yarn publish /srv/other", "npm unpublish x", "npm version patch"} {
		if v := Decide(on, Call{Role: RoleAssist, Subagent: true, Agent: "general-purpose", Kind: Shell, Command: line}); v.Outcome != Deny {
			t.Errorf("the assistant's sub-agent: %s passes", line)
		}
		story := on
		story.Role, story.Story = "", "S-0007"
		if v := Decide(story, Call{Story: "S-0007", Kind: Shell, Command: line}); v.Outcome != Allow {
			t.Errorf("a story's agent: %s: %s", line, v.Reason)
		}
	}
	if v := Decide(on, Call{Role: RoleAssist, Subagent: true, Agent: "general-purpose", Kind: Shell, Command: "npm test"}); v.Outcome != Allow {
		t.Errorf("the assistant's sub-agent: npm test: %s", v.Reason)
	}
	// a project's role file from before the permission grants no publish
	file, ok := roles.BaselineFor("design", RoleAssist)
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	setting := manifest.AssistantPermissionKey(manifest.PermitPublishPackages)
	file.Permissions = slices.DeleteFunc(slices.Clone(file.Permissions), func(p roles.Permission) bool { return p.Setting == setting })
	old := on
	old.RoleFile = &file
	if v := assistantRuns(old, "npm publish /srv/other"); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, noSuchCall) {
		t.Errorf("a role file from before publish_packages: %+v", v)
	}
	if v := assistantRuns(old, "npm unpublish x"); v.Outcome != Deny || !strings.Contains(v.Reason, takesBack) {
		t.Errorf("an unpublish under that file: %+v", v)
	}
}

// S-0976: with no Folder, the file system says what is a folder.
func TestAPackageIsAFolderOnDisk(t *testing.T) {
	top := t.TempDir()
	pack := filepath.Join(top, "x.tgz")
	if err := os.WriteFile(pack, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	g := assisting(manifest.Permissions{PublishPackages: true})
	g.Folder = nil
	if v := assistantRuns(g, "npm publish "+top); v.Outcome != Allow {
		t.Errorf("a folder: %s", v.Reason)
	}
	for _, p := range []string{pack, filepath.Join(top, "none")} {
		if v := assistantRuns(g, "npm publish "+p); v.Outcome != Deny || !strings.Contains(v.Reason, "is no folder") {
			t.Errorf("%s: %+v", p, v)
		}
	}
}
