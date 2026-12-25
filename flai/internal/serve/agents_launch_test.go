package serve

import (
	"strings"
	"testing"
)

// S-1056, ADR-0402: what the launcher says of a story that has had its agent
// since it entered ready names Retry on its page, which restarts it, and no
// command to type.
func TestTriedNamesRetryAndNoCommand(t *testing.T) {
	const id = "S-0007"
	why := tried(id, &AgentRun{Started: "2026-12-25T08:00:00Z", Outcome: OutcomeFailed, Why: "ended (exit 0)"})
	for _, want := range []string{id + " has had its agent since it entered ready", "failed: ended (exit 0)", "it gets another when it enters ready again, its agent is changed, or it is restarted, with Retry on its page"} {
		if !strings.Contains(why, want) {
			t.Errorf("tried says %q, want %q in it", why, want)
		}
	}
	if strings.Contains(why, "flai serve agent restart") {
		t.Errorf("tried still names the command: %q", why)
	}
}
