package hostapi

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// usageMeasureTimeout bounds usage.measure's run once detached from its
// request: it reads every log flai serve kept of the project's agents and
// may ask a provider's gateway what each run through it charged, which for
// a project of hundreds of stories takes minutes, and a page closed meanwhile
// must not stop it halfway through writing the items' usage.
const usageMeasureTimeout = 30 * time.Minute

func init() { registerWrites(fixedTable(usageSpecs)) }

// usageSpecs are the writes that measure what the project's agents spent.
func usageSpecs() map[string]spec {
	return map[string]spec{
		// usage.measure: every story of the project flai serve kept a log of
		// an agent for, measured from those logs and its usage written in the
		// items, its epic summed again, as flai serve agent usage --all
		// --write does (S-1044), to fill in stories worked before flai
		// measured them or whose measure was cut short. Under the agent host
		// action, since flai serve keeps the logs of the agents it starts
		// under it; detached, since it can take minutes.
		"usage.measure": {action: ActionAgent, describe: describeUsageMeasure, detachTimeout: usageMeasureTimeout, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"serve", "agent", "usage", "--all", "--write"}, "", nil
		}},
	}
}

// describeUsageMeasure reads flai serve agent usage --json's list for the
// journal: the stories measured, the items whose usage was written, and the
// runs whose gateway did not say what it charged. A run that wrote nothing,
// every item already saying what the logs do, is done all the same.
func describeUsageMeasure(res any, err *channel.Error) (outcome, detail string) {
	if err != nil {
		return "failed", err.Message
	}
	w, _ := res.(Written)
	var said []struct {
		Changed []string          `json:"changed"`
		Unread  []json.RawMessage `json:"unread"`
	}
	_ = json.Unmarshal(w.Data, &said)
	written := map[string]bool{}
	unread := 0
	for _, m := range said {
		for _, id := range m.Changed {
			written[id] = true
		}
		unread += len(m.Unread)
	}
	detail = fmt.Sprintf("measured %s from flai serve's logs", howMany(len(said), "story", "stories"))
	if len(written) == 0 {
		detail += "; every item said so already, nothing written"
	} else {
		detail += "; usage written to " + howMany(len(written), "item", "items")
	}
	if unread > 0 {
		detail += fmt.Sprintf("; %s through a provider whose gateway did not say what it charged, asked again next time", howMany(unread, "run", "runs"))
	}
	return "done", detail
}

// howMany is n with the noun one or many takes.
func howMany(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
