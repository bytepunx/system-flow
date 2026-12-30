package hostapi

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

func init() { registerWrites(fixedTable(forgePushSpecs)) }

// forgePushSpecs are the writes of a story's branch to the forge (S-1042):
// forge.push pushes it to origin and opens or updates its pull request, as
// flai forge push does on the operator's word, under the forge host action.
func forgePushSpecs() map[string]spec {
	return map[string]spec{
		// forge.push: the story id's branch pushed and its pull request opened
		// or updated, answered with the state flai forge push --json prints.
		// flai exits 1 when nothing was done (the story is not in review) or
		// the push or the request failed, with the state still printed: each
		// is answered as a rule, with flai's reason and the state as data, so
		// that the dashboard tells a skipped push from a failed one by its
		// outcome.
		"forge.push": asRule(spec{action: ActionForge, describe: describeForgePush, build: forgePush}),
	}
}

// forgePush builds flai forge push for the story the params name as id,
// refused before anything runs when id is not a story's ID, and as a rule
// naming acceptance.mode in a project whose manifest does not accept by pull
// request, or cannot be read to say.
func forgePush(p channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		ID string `json:"id"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	if e := needStory(in.ID); e != nil {
		return nil, "", e
	}
	m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
	if err != nil {
		return nil, "", &channel.Error{Code: Rule, Message: fmt.Sprintf("cannot read the project's manifest to check acceptance.mode, so %s is not pushed to the forge: %v; fix system-flow.yaml and push again", in.ID, err)}
	}
	if !m.Acceptance.PullRequest() {
		return nil, "", &channel.Error{Code: Rule, Message: fmt.Sprintf("acceptance.mode is %s, so %s is accepted on this machine and nothing is pushed to the forge: set acceptance.mode: pull-request in system-flow.yaml to push stories and open their pull requests", m.Acceptance.ModeOrDefault(), in.ID)}
	}
	return []string{"forge", "push", in.ID}, "", nil
}

// describeForgePush says for the journal what a push did: the branch pushed,
// or found on origin already, and the pull request, or why nothing was done,
// refused for a push flai skipped and failed for one that failed.
func describeForgePush(res any, err *channel.Error) (outcome, detail string) {
	if err != nil {
		data, _ := err.Data.(map[string]any)
		if data["outcome"] == "skipped" {
			return "refused", err.Message
		}
		return "failed", err.Message
	}
	w, _ := res.(Written)
	var said struct {
		Story       string `json:"story"`
		Outcome     string `json:"outcome"`
		PullRequest int    `json:"pull_request"`
		Request     string `json:"request"`
	}
	_ = json.Unmarshal(w.Data, &said)
	detail = "pushed " + said.Story
	if said.Outcome == "up-to-date" {
		detail = "origin had " + said.Story + "'s branch already"
	}
	if said.Request != "" {
		detail += fmt.Sprintf("; pull request #%d %s", said.PullRequest, said.Request)
	}
	return "done", detail
}
