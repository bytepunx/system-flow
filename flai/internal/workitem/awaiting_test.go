package workitem

import "testing"

// S-1067, ADR-0205: AwaitingThread reads back the thread that
// AwaitingOperatorReason wrote, and names none for a reason that only
// resembles it.
func TestAwaitingThreadReadsOnlyFlaiServesReason(t *testing.T) {
	if got := AwaitingOperatorReason("TH-0042"); got != "awaiting the operator on TH-0042" {
		t.Errorf("AwaitingOperatorReason: %q", got)
	}
	for reason, want := range map[string]string{
		AwaitingOperatorReason("TH-0042"):            "TH-0042",
		"awaiting the operator on TH-12345":          "TH-12345",
		"awaiting the operator on TH-12":             "",
		"awaiting the operator on TH-0001 and more":  "",
		"waiting on TH-0001":                         "",
		"still awaiting the operator on TH-0001":     "",
		"awaiting the operator on TH-0001\n":         "",
		"Awaiting the operator on TH-0001":           "",
		"awaiting the operator on S-0001":            "",
		"":                                           "",
		"waiting on the operator's answer on design": "",
	} {
		if got := AwaitingThread(reason); got != want {
			t.Errorf("AwaitingThread(%q) = %q, want %q", reason, got, want)
		}
	}
}

// S-1067: OpenBlock is the reason of the last blocked interval with no end;
// an item whose intervals are all closed has none, and AwaitingOperatorOn
// names a thread only through an open interval in flai serve's words.
func TestOpenBlockIsTheLastIntervalWithNoEnd(t *testing.T) {
	for _, tc := range []struct {
		name    string
		blocked []Block
		reason  string
		open    bool
		thread  string
	}{
		{"never blocked", nil, "", false, ""},
		{"closed", []Block{{From: "a", Until: "b", Reason: AwaitingOperatorReason("TH-0001")}}, "", false, ""},
		{"open after a closed one", []Block{
			{From: "a", Until: "b", Reason: "waiting on X"},
			{From: "c", Reason: AwaitingOperatorReason("TH-0002")},
		}, AwaitingOperatorReason("TH-0002"), true, "TH-0002"},
		{"an agent's block", []Block{{From: "a", Reason: "waiting on TH-0003"}}, "waiting on TH-0003", true, ""},
	} {
		it := &Item{ID: "S-0001", Blocked: tc.blocked}
		reason, open := it.OpenBlock()
		if reason != tc.reason || open != tc.open {
			t.Errorf("%s: OpenBlock() = %q, %v, want %q, %v", tc.name, reason, open, tc.reason, tc.open)
		}
		if got := it.AwaitingOperatorOn(); got != tc.thread {
			t.Errorf("%s: AwaitingOperatorOn() = %q, want %q", tc.name, got, tc.thread)
		}
	}
}
