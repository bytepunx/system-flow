package manifest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// nineClasses are the delegate's classes, in the order ADR-0433 §4 lists them.
var nineClasses = []string{"design", "scope", "waivers", "protected_paths", "figures", "spend", "host", "outside", "routine"}

const delegateTop = "version: 1\nname: demo\nlayout:\n  design: d\n  docs: docs\n  wip: wip\n"

// ADR-0433 §4: each of the nine classes is on for the delegate when its key
// is absent or true, and off when it is false; a manifest with no delegate,
// and one with an empty block, loads with each on and no error.
func TestDelegateDecidesEachClassUnlessItIsOff(t *testing.T) {
	if got := DelegateClassNames(); !slices.Equal(got, nineClasses) {
		t.Fatalf("the classes are %v, want %v", got, nineClasses)
	}
	for _, body := range []string{"", "roles:\n  delegate:\n", "roles:\n  delegate:\n    permissions:\n", "roles:\n  delegate:\n    permissions: {}\n", "roles:\n  delegate:\n    after: 1h\n"} {
		m := loaded(t, []byte(delegateTop+body))
		for _, class := range nineClasses {
			if !m.DelegateDecides(class) {
				t.Errorf("%s is off in a manifest that does not name it:\n%s", class, body)
			}
		}
		if errs := m.RoleErrors(); len(errs) != 0 {
			t.Errorf("errors %q of\n%s", errs, body)
		}
	}
	for _, class := range nineClasses {
		for _, on := range []bool{true, false} {
			m := loaded(t, []byte(fmt.Sprintf("%sroles:\n  delegate:\n    permissions:\n      %s: %v\n", delegateTop, class, on)))
			for _, other := range nineClasses {
				if got, want := m.DelegateDecides(other), on || other != class; got != want {
					t.Errorf("%s: %v: the delegate decides %s: %v, want %v", class, on, other, got, want)
				}
			}
			if errs := m.RoleErrors(); len(errs) != 0 {
				t.Errorf("%s: %v: %q", class, on, errs)
			}
			if got := m.UndeclaredRoleSettings(map[string][]string{"delegate": nil}); len(got) != 0 {
				t.Errorf("%s: %v is warned of: %q", class, on, got)
			}
		}
	}
	for _, name := range []string{"", "desing", PermitPublish, "after"} {
		if (Manifest{}).DelegateDecides(name) {
			t.Errorf("the delegate decides %q, which is no class", name)
		}
	}
}

// ADR-0433 §4: on when absent is the delegate's classes' alone. An absent
// permission of the orchestrator, the assistant, or a role a project defines
// is off, and a class is on for none of them.
func TestAnAbsentPermissionOfAnyOtherRoleIsOff(t *testing.T) {
	m := loaded(t, []byte(delegateTop+"orchestration:\n  policy: fifo\nroles:\n  assistant:\n    permissions: {}\n  reviewer:\n    permissions: {}\n  delegate:\n    after: 1h\n"))
	for name, p := range map[string]Permissions{"the orchestrator": m.Orchestration.Permissions, "the assistant": m.Roles["assistant"].Permissions,
		"the reviewer": m.Roles["reviewer"].Permissions, "the delegate": m.Roles["delegate"].Permissions, "a role not there": m.Roles["absent"].Permissions} {
		for _, perm := range slices.Concat(PermissionNames, AssistantOnly, nineClasses) {
			if p.Allows(perm) {
				t.Errorf("%s has %s on, and the manifest does not write it", name, perm)
			}
		}
	}
	if on := m.AssistantPermitted(); len(on) != 0 {
		t.Errorf("the assistant is permitted %v", on)
	}
	for _, perm := range AssistantPermissions {
		if s, ok := SettingFor(AssistantPermissionKey(perm)); !ok || s.Default != "false" {
			t.Errorf("%s: %+v, %v", perm, s, ok)
		}
	}
}

// ADR-0433 §4: a class written by hand as anything but true or false, an
// empty value included, is off, and its error names its key and the values.
func TestAClassFlaiCannotReadIsOff(t *testing.T) {
	for _, class := range nineClasses {
		for value, want := range map[string]string{
			"":         "is empty, so the delegate does not decide that class; write true or false",
			"null":     "is empty, so",
			"maybe":    `"maybe" is neither true nor false, so the delegate does not decide that class; write one of the two, or remove it for true; the classes are design, scope, `,
			"on":       `"on" is neither true nor false`,
			`"true"`:   `"true" is neither true nor false`,
			"1":        `"1" is neither true nor false`,
			"[true]":   `"[true]" is neither true nor false`,
			"{a: yes}": "is neither true nor false",
		} {
			m := loaded(t, []byte(delegateTop+"roles:\n  delegate:\n    permissions:\n      "+class+": "+value+"\n"))
			if m.DelegateDecides(class) {
				t.Errorf("%s: %s is on", class, value)
			}
			errs := m.RoleErrors()
			if len(errs) != 1 || !strings.HasPrefix(errs[0], "roles.delegate.permissions."+class+" ") || !strings.Contains(errs[0], want) {
				t.Errorf("%s: %s: %q, want one error with %s", class, value, errs, want)
			}
		}
	}
}

// ADR-0433 §4: a class under another role's permissions, or the
// orchestrator's, is an error naming the delegate's key, whatever its value;
// a key under the delegate's that is no class is one that lists the nine, an
// existing permission among them, whatever its value.
func TestAClassIsTheDelegatesAloneAndItsOnlyPermission(t *testing.T) {
	for _, class := range nineClasses {
		for _, value := range []string{"true", "false", "maybe"} {
			m := loaded(t, []byte(delegateTop+"orchestration:\n  permissions:\n    "+class+": "+value+"\nroles:\n  assistant:\n    permissions:\n      "+class+": "+value+"\n  reviewer:\n    permissions:\n      "+class+": "+value+"\n"))
			want := "is not read: only the delegate has that class of decision; set roles.delegate.permissions." + class + " instead, or remove it"
			if got := m.Orchestration.Errors(); !slices.Equal(got, []string{"orchestration.permissions." + class + " " + want}) {
				t.Errorf("orchestration %s: %s: %q", class, value, got)
			}
			if got := m.RoleErrors(); !slices.Equal(got, []string{"roles.assistant.permissions." + class + " " + want, "roles.reviewer.permissions." + class + " " + want}) {
				t.Errorf("roles %s: %s: %q", class, value, got)
			}
			if !m.DelegateDecides(class) {
				t.Errorf("another role's %s turned the delegate's off", class)
			}
		}
	}
	for _, k := range []string{"desing", PermitPublish, PermitUseKluster, "keep_removals"} {
		for _, value := range []string{"true", "false"} {
			m := loaded(t, []byte(delegateTop+"roles:\n  delegate:\n    permissions:\n      "+k+": "+value+"\n"))
			want := "roles.delegate.permissions." + k + " is no class of decision the delegate makes; write one of " + strings.Join(nineClasses, ", ") + ", or remove it"
			if got := m.RoleErrors(); !slices.Equal(got, []string{want}) {
				t.Errorf("%s: %s: %q, want %q", k, value, got, want)
			}
			if got := m.UndeclaredRoleSettings(map[string][]string{"delegate": nil}); len(got) != 0 {
				t.Errorf("%s: %s is reported twice: %q", k, value, got)
			}
		}
	}
}

// ADR-0433 §4: flai manifest set writes each class false, and true or an
// unset removes it, with the blocks it leaves empty, so that the manifest is
// as it was; a class kept beside it, and a comment, stay.
func TestEditSettingsWritesEachClass(t *testing.T) {
	file := filepath.Join(t.TempDir(), File)
	read := func() string {
		t.Helper()
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, before := range []string{settingsFixture, delegateTop, delegateTop + "roles:\n  delegate:\n    after: 1h   # mine\n",
		delegateTop + "roles:\n  delegate:\n    # why\n    permissions:\n      spend: false   # mine\n    after: 1h\n"} {
		for _, class := range nineClasses {
			if strings.Contains(before, class+": false") {
				continue
			}
			key := "roles.delegate.permissions." + class
			for _, back := range []struct {
				set   []Assignment
				unset []string
			}{{[]Assignment{{key, "true"}}, nil}, {nil, []string{key}}} {
				if err := os.WriteFile(file, []byte(before), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := WriteSettings(file, []Assignment{{key, "false"}}, nil); err != nil {
					t.Fatalf("%s=false: %v", key, err)
				}
				if m := loaded(t, []byte(read())); m.DelegateDecides(class) || !strings.Contains(read(), "      "+class+": false\n") {
					t.Errorf("%s=false reads as on:\n%s", key, read())
				}
				if err := WriteSettings(file, back.set, back.unset); err != nil {
					t.Fatalf("set %v, unset %v: %v", back.set, back.unset, err)
				}
				if got := read(); got != before {
					t.Errorf("set %v, unset %v after false:\n%s\nwant\n%s", back.set, back.unset, got, before)
				}
			}
		}
	}
}

// ADR-0433 §4: a key that is no class, a value that is neither true nor
// false, and a class of another role or the orchestrator's are refused with
// what to choose from, and the manifest is left as it was; true mends a class
// written by hand that flai cannot read.
func TestEditSettingsRefusesAClassThatIsNone(t *testing.T) {
	file := filepath.Join(t.TempDir(), File)
	if err := os.WriteFile(file, []byte(settingsFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	nine := strings.Join(nineClasses, ", ")
	for _, c := range []struct{ key, value, reason string }{
		{"roles.delegate.permissions.desing", "false", "is no class of decision the delegate makes; write one of " + nine},
		{"roles.delegate.permissions.publish", "true", "write one of " + nine},
		{"roles.delegate.permissions.answer_threads", "recommend", "write one of " + nine},
		{"roles.delegate.permissions.confirm_after", "1h", "write one of " + nine},
		{"roles.delegate.permissions.", "true", "write one of " + nine},
		{"roles.delegate.permissions.design.x", "true", "write one of " + nine},
		{"roles.delegate.permissions.design", "maybe", `"maybe" is not true or false; the classes are ` + nine},
		{"roles.delegate.permissions.design", "", "is empty; give a value, or unset it for its default; the classes are " + nine},
		{"roles.reviewer.permissions.design", "false", "only the delegate has that class of decision; set roles.delegate.permissions.design instead"},
		{"roles.assistant.permissions.spend", "true", "only the delegate has that class of decision; set roles.delegate.permissions.spend instead"},
		{"roles.orchestrator.permissions.host", "true", "set roles.delegate.permissions.host instead"},
		{"orchestration.permissions.routine", "true", "set roles.delegate.permissions.routine instead"},
		{"roles.reviewer.permissions.desing", "true", "roles.delegate.permissions.<class> (<class> one of " + nine + ")"},
	} {
		err := WriteSettings(file, []Assignment{{c.key, c.value}}, nil)
		var refused *RefusedError
		if !errors.As(err, &refused) {
			t.Errorf("%s=%s: want a refusal, got %v", c.key, c.value, err)
		} else if p := refused.Problems; len(p) != 1 || p[0].Field != c.key || !strings.Contains(p[0].Reason, c.reason) {
			t.Errorf("%s=%s: want ...%s..., got %+v", c.key, c.value, c.reason, p)
		}
		if data, err := os.ReadFile(file); err != nil || string(data) != settingsFixture {
			t.Errorf("%s=%s was refused but changed the manifest: %v\n%s", c.key, c.value, err, data)
		}
	}

	out, err := EditSettings([]byte(delegateTop+"roles:\n  delegate:\n    permissions:\n      design: maybe\n"), []Assignment{{"roles.delegate.permissions.design", "true"}}, nil)
	if err != nil || string(out) != delegateTop {
		t.Errorf("true over a value flai cannot read: %v\n%s", err, out)
	}
}

// ADR-0433 §4: each class is listed to the operator with its default, on, and
// what it covers, off when it is off or flai cannot read it.
func TestEachClassIsListedWithWhatItCovers(t *testing.T) {
	m := loaded(t, []byte(delegateTop+"roles:\n  delegate:\n    permissions:\n      spend: false\n      host: true\n      routine: maybe\n"))
	got := m.RoleSettingValues(DelegateRole, nil, nil)[2:]
	for i, class := range nineClasses {
		v := got[i]
		off := class == "spend" || class == "routine"
		if v.Key != "roles.delegate.permissions."+class || v.Kind != KindBoolean || v.Default != "true" || !slices.Equal(v.Values, []string{"true", "false"}) ||
			v.Set != off || (off && v.Value != false) || (!off && v.Value != nil) {
			t.Errorf("%s is listed as %+v", class, v)
		}
		if covers := DelegateClasses[i].Covers; !strings.EqualFold(strings.TrimSuffix(v.Meaning, ". Off, the delegate leaves such a thread to you."), covers) || covers == "" {
			t.Errorf("%s does not say what it covers, %q: %s", class, covers, v.Meaning)
		}
	}
	if len(got) != len(nineClasses) {
		t.Errorf("%d settings after the agent and the wait, want the nine classes: %+v", len(got), got)
	}
}
