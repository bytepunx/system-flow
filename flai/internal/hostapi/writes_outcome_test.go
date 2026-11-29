package hostapi

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// ADR-0331 §3: Resolve runs flai accept <id> --resolve --by orchestrator
// --json in the project, refused, running nothing, for an ID that is not an
// item's and while accept_reviews is off, naming the permission; it answers
// flai's job, maps exit 4 to Refused with the refusal's data, and journals
// each request it ran with who asked.
func TestAccepterResolveAsksForTheOrchestratorsRebaseAndResolve(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	at := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0001","job":"S-0001-20261129T090000Z","started":true}`)}}
	ac := Accepter{Run: rec.run, Now: func() time.Time { return at }, Host: Host{Record: func(e Entry) { journal = append(journal, e) }}}
	resolve := func(id string) (Written, *channel.Error) {
		return ac.Resolve(context.Background(), p, "mcp.resolve", "orchestrator (claude)", id)
	}

	_, e := resolve("S-0001")
	if e == nil || e.Code != Rule || len(rec.runs) != 0 || len(journal) != 0 {
		t.Fatalf("with accept_reviews off nothing runs and nothing is journalled: %+v, ran %d, journal %+v", e, len(rec.runs), journal)
	}
	if want := "the orchestrator asks for a story's rebase and resolve only with orchestration.permissions.accept_reviews, which is off: ask the operator with thread_open on S-0001"; e.Message != want {
		t.Errorf("the refusal must name the permission:\n got %q\nwant %q", e.Message, want)
	}

	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, e := resolve("S-0001; rm"); e == nil || e.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
		t.Errorf("an ID that is not an item's is refused before flai runs: %+v", e)
	}
	w, e := resolve("S-0001")
	if e != nil || len(rec.runs) != 1 || rec.runs[0].Dir != p.Root || !strings.Contains(string(w.Data), `"job":"S-0001-20261129T090000Z"`) {
		t.Fatalf("with accept_reviews on: %+v %+v %s", e, rec.runs, w.Data)
	}
	if got, want := strings.Join(rec.runs[0].Args, " "), "accept S-0001 --resolve --by=orchestrator --json"; got != want {
		t.Errorf("ran %q, want %q", got, want)
	}

	rec.ran = Ran{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0001","reason":"nothing holds S-0001's acceptance"}}`),
		Events: []map[string]any{{"level": "FATAL", "err": "nothing holds S-0001's acceptance"}}}
	_, e = resolve("S-0001")
	if e == nil {
		t.Fatal("exit 4 must be refused")
	}
	if data, _ := e.Data.(map[string]any); e.Code != Refused || e.Message != "nothing holds S-0001's acceptance" || data["id"] != "S-0001" {
		t.Errorf("exit 4 is Refused with the refusal as data: %+v", e)
	}

	want := []Entry{
		{At: "2026-11-29T09:00:00Z", Action: ActionOrchestrate, Method: "mcp.resolve", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "done", Detail: "asked for the rebase and resolve of S-0001"},
		{At: "2026-11-29T09:00:00Z", Action: ActionOrchestrate, Method: "mcp.resolve", Project: p.Key, Root: p.Root, By: "orchestrator (claude)", Outcome: "failed", Detail: "nothing holds S-0001's acceptance"},
	}
	if len(journal) != len(want) {
		t.Fatalf("journal: %+v", journal)
	}
	for i := range want {
		if journal[i] != want[i] {
			t.Errorf("entry %d:\n got %+v\nwant %+v", i, journal[i], want[i])
		}
	}
}
