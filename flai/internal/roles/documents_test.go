package roles

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// documentCalls are the calls edit_documents opens, each with the condition
// it stands under (ADR-0434 § 2).
var documentCalls = map[string]string{
	"flai doc save":   CondUnderDocuments,
	"flai file save":  CondUnderDocuments,
	"flai adr new":    CondOnMain,
	"flai adr accept": CondOnMain,
	"flai adr topics": CondOnMain,
}

// grantFindings are what Validate says of r, but for its definition's tools.
func grantFindings(r Role) string {
	var got []string
	for _, p := range Validate([]Role{r}, "design", Vocabulary{}) {
		if p.Code != CodeDefinition {
			got = append(got, p.Code+": "+p.Message)
		}
	}
	return strings.Join(got, "\n")
}

// S-1131, ADR-0434: the assistant's file grants a save, and a decision's
// record, in its permissions entry for edit_documents alone, each under its
// condition; plainly, under another setting, outside any, or under the
// other's condition each is a finding.
func TestTheAssistantIsGrantedDocumentsUnderEditDocuments(t *testing.T) {
	base, ok := BaselineFor("design", "assist")
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	const own, commands = "roles.assistant.permissions.edit_documents", "roles.assistant.permissions.run_commands"
	granting := func(setting string, call Call) Role {
		r := base
		r.Permissions, r.Definition.Tools = nil, nil
		if setting == "" {
			r.Commands = append(slices.Clone(base.Commands), call)
		} else {
			r.Permissions = []Permission{{Setting: setting, Commands: []Call{call}}}
		}
		return r
	}
	for call, when := range documentCalls {
		other := CondOnMain
		if when == CondOnMain {
			other = CondUnderDocuments
		}
		plain := CodeGrant + ": " + call + " named plainly allows " + call + ", which only the operator's settings allow; name it under " + when + " in the permissions entry for " + own
		gated := CodeGrant + ": " + call + " when " + when + " is gated by edit_documents but is named "
		for _, c := range []struct {
			name, setting string
			call          Call
			want          string
		}{
			{"under its condition", own, Call{Call: call, When: when}, ""},
			{"named plainly", own, Call{Call: call}, plain},
			{"named plainly under no setting", "", Call{Call: call}, plain},
			{"under no setting", "", Call{Call: call, When: when}, gated + "outside any permission"},
			{"under run_commands", commands, Call{Call: call, When: when}, gated + "under run_commands"},
			{"under the other condition", own, Call{Call: call, When: other}, CodeFile + ": condition " + other + " does not qualify " + call},
		} {
			if said := grantFindings(granting(c.setting, c.call)); (c.want == "") != (said == "") || !strings.Contains(said, c.want) {
				t.Errorf("%s %s: %q, want %q", call, c.name, said, c.want)
			}
		}
	}
	for _, wild := range []string{"flai doc *", "flai adr *"} {
		if said := grantFindings(granting("", Call{Call: wild})); !strings.Contains(said, CodeGrant+": "+wild+" named plainly allows flai ") {
			t.Errorf("%s: %q, want it refused for the command it reaches", wild, said)
		}
	}
}

// S-1131, ADR-0434: another role's file names these commands plainly, as it
// could before the permission was there, and never the permission, nor a
// condition it gates.
func TestAnotherRoleNamesDocumentCommandsPlainly(t *testing.T) {
	curator, ok := BaselineFor("design", "curate")
	if !ok {
		t.Fatal("flai carries no curator")
	}
	for _, call := range append(slices.Collect(maps.Keys(documentCalls)), "flai adr *") {
		r := curator
		r.Commands = append(slices.Clone(curator.Commands), Call{Call: call})
		if said := grantFindings(r); said != "" {
			t.Errorf("the curator's %s: %q, want it taken", call, said)
		}
	}
	for call, when := range documentCalls {
		r := curator
		r.Commands = append(slices.Clone(curator.Commands), Call{Call: call, When: when})
		if said := grantFindings(r); !strings.Contains(said, call+" when "+when+" is gated by edit_documents but is named outside any permission") {
			t.Errorf("the curator's %s under %s: %q", call, when, said)
		}
		r = curator
		r.Permissions = []Permission{{Setting: "roles.curator.permissions.edit_documents", Commands: []Call{{Call: call, When: when}}}}
		if said := grantFindings(r); !strings.Contains(said, CodeGrant+": permission edit_documents is the assistant's alone, so no setting grants it to curator") {
			t.Errorf("the curator's %s under the permission: %q", call, said)
		}
	}
	for _, call := range AssistantGated {
		if !slices.Contains(PlainGated, call) || documentCalls[call] == "" {
			t.Errorf("%s is the assistant's gated call and is not plain-gated, or has no condition", call)
		}
	}
}
