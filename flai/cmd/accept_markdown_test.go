package cmd

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/verify"
)

// S-1035 (ADR-0402): the refusal of an acceptance for lint the fix left
// carries Accept for its story, in the error, in the refusal flai accept
// --json prints, and in the fatal event, with exit 4 as before; its words are
// as before.
func TestUnfixedRefusalCarriesAcceptT4404(t *testing.T) {
	t.Setenv("LOG_FORMAT", "json")
	res := verify.Result{Tiers: []verify.TierResult{
		{Name: "markdown", State: verify.Failed, Findings: []verify.Finding{
			{Name: "MD009", Path: "wip/a.md", Line: 3, Message: "trailing spaces"},
		}},
	}}
	at := unfixedAt{root: "/repo", checkout: verify.CheckoutMain, where: "the main checkout's uncommitted files", fixIn: "in the main checkout"}
	var err error = unfixedError("S-0009", at, res)
	want := "rule: S-0009 cannot be accepted: the main checkout's uncommitted files hold lint the fix of the markdown tier could not fix:\n" +
		"  wip/a.md:3: trailing spaces (markdown, MD009)\n" +
		"correct them in the main checkout and run flai accept S-0009 again"
	if err.Error() != want {
		t.Errorf("the words must stay:\n%s\nwant:\n%s", err, want)
	}
	if acts := errorActions(err); len(acts) != 1 || !hasAcceptT4404(acts, "S-0009") {
		t.Errorf("the refusal must carry Accept S-0009: %+v", acts)
	}

	// without --json the refusal is returned as it is
	a := &app{out: &bytes.Buffer{}, errOut: &bytes.Buffer{}}
	if got := a.acceptRefused(err); got != err { //nolint:errorlint // the very error, not one in its chain
		t.Errorf("without --json the refusal is the error itself: %v", got)
	}

	var out, errOut bytes.Buffer
	a = &app{out: &out, errOut: &errOut, jsonOut: true}
	refused := a.acceptRefused(err)
	var printed struct {
		Refused struct {
			ID       string               `json:"id"`
			Reason   string               `json:"reason"`
			Findings []verify.FileFinding `json:"findings"`
			Actions  []actions.Action     `json:"actions"`
		} `json:"refused"`
	}
	if jerr := json.Unmarshal(out.Bytes(), &printed); jerr != nil {
		t.Fatalf("%v: %s", jerr, out.String())
	}
	if printed.Refused.ID != "S-0009" || "rule: "+printed.Refused.Reason != want || len(printed.Refused.Findings) != 1 {
		t.Errorf("the printed refusal keeps its id, reason, and findings: %+v", printed.Refused)
	}
	if len(printed.Refused.Actions) != 1 || !hasAcceptT4404(printed.Refused.Actions, "S-0009") || printed.Refused.Actions[0].Label != "Accept" {
		t.Errorf("the printed refusal must carry Accept S-0009: %+v", printed.Refused.Actions)
	}
	if refused.Error() != want || !hasAcceptT4404(errorActions(refused), "S-0009") {
		t.Errorf("the exit keeps the words and the actions: %v %+v", refused, errorActions(refused))
	}
	if code := a.exitCode(refused); code != exitDocRefused {
		t.Errorf("exit %d, want %d", code, exitDocRefused)
	}
	if acts := fatalActionsT4404(t, errOut.String()); len(acts) != 1 || !fatalHasAcceptT4404(acts, "S-0009") {
		t.Errorf("the fatal event must carry Accept S-0009: %v\n%s", acts, errOut.String())
	}
}
