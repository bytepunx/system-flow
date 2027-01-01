package manifest

import (
	"slices"
	"strings"
	"testing"
)

// delegateManifest is a manifest whose delegate has a class, a schedule, a
// wait, and an agent of its own.
const delegateManifest = `name: demo
roles:
  assistant:
    agent: {model: small}
  delegate:
    agent:
      model: large
      args: [a, b]
    after: 30m
    schedule: "0 * * * *"
    permissions:
      spend: false
`

func TestDelegateSettingsChangedNamesEachKey(t *testing.T) {
	// swap is delegateManifest with old replaced by text.
	swap := func(old, text string) string {
		t.Helper()
		if !strings.Contains(delegateManifest, old) {
			t.Fatalf("the manifest has no %q to replace", old)
		}
		return strings.Replace(delegateManifest, old, text, 1)
	}
	without, _, _ := strings.Cut(delegateManifest, "  delegate:\n") // the block is the file's last
	whole := []string{
		"roles.delegate.after", "roles.delegate.agent.args", "roles.delegate.agent.model",
		"roles.delegate.permissions.spend", "roles.delegate.schedule",
	}
	const class = "roles.delegate.permissions.spend"

	// Each case is compared both ways: what one adds, the other removes.
	for _, tc := range []struct {
		name          string
		before, after string
		want          []string
	}{
		{"the same file", delegateManifest, delegateManifest, nil},
		{"no file on either side", "", "", nil},

		{"a class changed", delegateManifest, swap("spend: false", "spend: true"), []string{class}},
		{"a class on by default written out", delegateManifest, swap("spend: false", "spend: false\n      design: true"), []string{"roles.delegate.permissions.design"}},
		{"the schedule changed", delegateManifest, swap("0 * * * *", "5 * * * *"), []string{"roles.delegate.schedule"}},
		{"the schedule removed", delegateManifest, swap("    schedule: \"0 * * * *\"\n", ""), []string{"roles.delegate.schedule"}},
		{"the wait changed", delegateManifest, swap("30m", "1h"), []string{"roles.delegate.after"}},
		{"the wait removed", delegateManifest, swap("    after: 30m\n", ""), []string{"roles.delegate.after"}},
		{"a key of agent changed", delegateManifest, swap("model: large", "model: small"), []string{"roles.delegate.agent.model"}},
		{"a key of agent removed", delegateManifest, swap("      model: large\n", ""), []string{"roles.delegate.agent.model"}},
		{"an item of a list changed", delegateManifest, swap("[a, b]", "[a, c]"), []string{"roles.delegate.agent.args"}},
		{"the order of a list changed", delegateManifest, swap("[a, b]", "[b, a]"), []string{"roles.delegate.agent.args"}},
		{"a key flai does not know", delegateManifest, swap("after: 30m", "after: 30m\n    colour: red"), []string{"roles.delegate.colour"}},
		{"a key with a dot in it", delegateManifest, swap("after: 30m", "after: 30m\n    permissions.spend: true"), []string{`roles.delegate."permissions.spend"`}},
		{"several keys", delegateManifest, swap("after: 30m\n    schedule: \"0 * * * *\"", "after: 1h"), []string{"roles.delegate.after", "roles.delegate.schedule"}},

		{"a string in place of a switch", delegateManifest, swap("spend: false", `spend: "false"`), []string{class}},
		{"no value in place of a switch", delegateManifest, swap("spend: false", "spend:"), []string{class}},
		{"a key without a value added", delegateManifest, swap("spend: false", "spend: false\n      host:"), []string{"roles.delegate.permissions.host"}},
		{"a map that lost its keys", delegateManifest, swap("permissions:\n      spend: false", "permissions:"), []string{class}},
		{"a single value in place of a map", delegateManifest, swap("permissions:\n      spend: false", "permissions: off"), []string{"roles.delegate.permissions", class}},
		{"a list in place of a map", delegateManifest, swap("permissions:\n      spend: false", "permissions: [spend]"), []string{"roles.delegate.permissions", class}},

		{"the whole block", delegateManifest, without, whole},
		{"all roles", delegateManifest, "name: demo\n", whole},
		{"roles without a value", delegateManifest, "name: demo\nroles:\n", whole},
		{"the whole file", delegateManifest, "", whole},
		{"a file of comments", delegateManifest, "# nothing\n", whole},
		{"a document put before it", delegateManifest, "name: demo\n---\n" + delegateManifest, whole},
		{"an empty block", "roles: {assistant: {after: 1h}}", "roles: {assistant: {after: 1h}, delegate: {}}", []string{"roles.delegate"}},
		{"a block without a value", "roles: {}", "roles:\n  delegate:\n", []string{"roles.delegate"}},
		{"an empty map in the block", "roles: {delegate: {after: 1h}}", "roles: {delegate: {after: 1h, permissions: {}}}", []string{"roles.delegate.permissions"}},
		{"a single value as the block", "roles: {}", "roles: {delegate: on}", []string{"roles.delegate"}},

		{"another role's settings", delegateManifest, swap("model: small", "model: large"), nil},
		{"another setting", delegateManifest, swap("name: demo", "name: other"), nil},
		{"a delegate that is not under roles", delegateManifest, delegateManifest + "delegate: {after: 1h}\n", nil},
		{"comments and blank lines", delegateManifest, swap("    after: 30m\n", "    # how long\n\n    after: 30m # half an hour\n"), nil},
		{"other order and layout", delegateManifest, `roles:
    delegate: {permissions: {"spend": false}, schedule: '0 * * * *', after: "30m", agent: {args: ["a", b], model: large}}
    assistant:
        agent:
            model: small
name: demo
`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, way := range []struct{ name, before, after string }{
				{"there", tc.before, tc.after},
				{"and back", tc.after, tc.before},
			} {
				got, err := DelegateSettingsChanged([]byte(way.before), []byte(way.after))
				if err != nil {
					t.Fatalf("%s: %v", way.name, err)
				}
				if !slices.Equal(got, tc.want) {
					t.Errorf("%s: got %q, want %q", way.name, got, tc.want)
				}
			}
		})
	}
}

// A value the block takes from elsewhere in the file counts as the block's,
// so a change there, outside the block's own lines, is found. This also pins
// how the YAML library resolves aliases and merge keys.
func TestDelegateSettingsChangedResolvesAliasesAndMergeKeys(t *testing.T) {
	const spend = "roles.delegate.permissions.spend"
	for _, tc := range []struct {
		name          string
		before, after string
		want          []string
	}{
		{
			"the value behind an alias",
			"x: &x false\nroles: {delegate: {permissions: {spend: *x}}}",
			"x: &x true\nroles: {delegate: {permissions: {spend: *x}}}",
			[]string{spend},
		},
		{
			"a map behind an alias",
			"x: &x {spend: false, host: true}\nroles: {delegate: {permissions: *x}}",
			"x: &x {spend: true, host: true}\nroles: {delegate: {permissions: *x}}",
			[]string{spend},
		},
		{
			"another role's block behind an alias",
			"roles:\n  assistant: &a {after: 1h}\n  delegate: *a\n",
			"roles:\n  assistant: &a {after: 2h}\n  delegate: *a\n",
			[]string{"roles.delegate.after"},
		},
		{
			"an alias in place of the same value",
			"x: &x true\nroles: {delegate: {permissions: {spend: true}}}",
			"x: &x true\nroles: {delegate: {permissions: {spend: *x}}}",
			nil,
		},
		{
			"an anchor the block does not use",
			"x: &x true\ny: &y true\nroles: {delegate: {permissions: {spend: *x}}}",
			"x: &x true\ny: &y false\nroles: {delegate: {permissions: {spend: *x}}}",
			nil,
		},
		{
			"a merged map",
			"x: &x {spend: false}\nroles:\n  delegate:\n    permissions:\n      <<: *x\n      host: true\n",
			"x: &x {spend: true}\nroles:\n  delegate:\n    permissions:\n      <<: *x\n      host: true\n",
			[]string{spend},
		},
		{
			"a merge key added to the file's top",
			"name: demo\n",
			"<<: {roles: {delegate: {after: 1h}}}\nname: demo\n",
			[]string{"roles.delegate.after"},
		},
		{
			"a merged value the block overrides",
			"x: &x {spend: false}\nroles:\n  delegate:\n    permissions:\n      <<: *x\n      spend: true\n",
			"x: &x {spend: true}\nroles:\n  delegate:\n    permissions:\n      <<: *x\n      spend: true\n",
			nil,
		},
		{
			// The decoder alone reads true on both sides.
			"the block's own value above a merge key",
			"x: &x {spend: true}\nroles:\n  delegate:\n    permissions:\n      spend: false\n      <<: *x\n",
			"x: &x {spend: true}\nroles:\n  delegate:\n    permissions:\n      spend: true\n      <<: *x\n",
			[]string{spend},
		},
		{
			// YAML reads false on both sides, and flai's decoder does not.
			"a merge key moved below the value it would replace",
			"x: &x {spend: true}\nroles:\n  delegate:\n    permissions:\n      <<: *x\n      spend: false\n",
			"x: &x {spend: true}\nroles:\n  delegate:\n    permissions:\n      spend: false\n      <<: *x\n",
			[]string{spend},
		},
		{
			// The decoder alone reads the last map's value on both sides.
			"the first map of a merged list",
			"x: &x {spend: true}\ny: &y {spend: false}\nroles:\n  delegate:\n    permissions:\n      <<: [*x, *y]\n",
			"x: &x {spend: false}\ny: &y {spend: false}\nroles:\n  delegate:\n    permissions:\n      <<: [*x, *y]\n",
			[]string{spend},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DelegateSettingsChanged([]byte(tc.before), []byte(tc.after))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A version that cannot be read is an error that names the side, never an
// answer that nothing changed.
func TestDelegateSettingsChangedRefusesWhatDoesNotParse(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"not valid YAML", "roles: {delegate: {after: 1h}", "does not parse"},
		{"a conflict marker", "<<<<<<< HEAD\nname: a\n=======\nname: b\n>>>>>>> x\n", "does not parse"},
		{"a key set twice", "roles:\n  delegate:\n    after: 1h\n    after: 2h\n", "already defined"},
		{"an alias of nothing", "roles: {delegate: *gone}", "gone"},
		{"a merge of what is no map", "roles:\n  delegate:\n    <<: 3\n", "does not parse"},
		{"a list", "- name: demo\n", "does not parse"},
		{"a single value", "demo\n", "does not parse"},
		{"roles that are a list", "roles: [delegate]\n", "roles in system-flow.yaml is not a map"},
		{"roles that are a single value", "roles: delegate\n", "roles in system-flow.yaml is not a map"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, side := range []struct {
				name          string
				before, after string
			}{
				{"the version before", tc.text, delegateManifest},
				{"the version after", delegateManifest, tc.text},
			} {
				got, err := DelegateSettingsChanged([]byte(side.before), []byte(side.after))
				if err == nil {
					t.Fatalf("%s: got %q and no error", side.name, got)
				}
				if got != nil || !strings.Contains(err.Error(), side.name) || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("%s: got %q and %q, want no keys and an error with %q", side.name, got, err, tc.want)
				}
			}
		})
	}
}
