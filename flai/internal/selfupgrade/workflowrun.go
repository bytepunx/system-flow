package selfupgrade

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// ReleaseWorkflow is the file of the GitHub workflow that builds and
// publishes a flai release when its tag is pushed, under .github/workflows/.
const ReleaseWorkflow = "release-flai.yml"

// conclusionSuccess is the conclusion GitHub gives a run that passed.
const conclusionSuccess = "success"

// WorkflowRun is the newest run of the release workflow for one flai tag; the
// zero value is a tag that started none.
type WorkflowRun struct {
	// Found says whether the tag started a run.
	Found bool
	// Ended says whether the run has ended; until then it is queued, waits,
	// or runs, and has no conclusion.
	Ended bool
	// Conclusion is how an ended run ended, in GitHub's words: success,
	// failure, cancelled, timed_out, and others.
	Conclusion string
	// URL is the run's page, "" when GitHub gave none that is safe to link.
	URL string
}

// Passed says whether the run ended with success.
func (r WorkflowRun) Passed() bool { return r.Ended && r.Conclusion == conclusionSuccess }

type ghRuns struct {
	Runs []ghRun `json:"workflow_runs"`
}

type ghRun struct {
	HeadBranch string `json:"head_branch"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HTMLURL    string `json:"html_url"`
}

// ReleaseRun answers the newest run of ReleaseWorkflow that pushing the tag
// of the flai release version started, from the repository, with the token,
// and with the retries List reads the releases with. GitHub gives a tag
// push's run the tag as its head branch.
func ReleaseRun(ctx context.Context, opt Options, version string) (WorkflowRun, error) {
	opt.defaults()
	tag := TagPrefix + strings.TrimPrefix(version, "v")
	q := url.Values{"event": {"push"}, "branch": {tag}, "per_page": {"1"}}
	var page ghRuns
	if _, err := opt.getPage(ctx, fmt.Sprintf("%s/repos/%s/actions/workflows/%s/runs?%s", opt.APIBase, opt.Repo, ReleaseWorkflow, q.Encode()), &page); err != nil {
		return WorkflowRun{}, fmt.Errorf("read the %s run of %s in %s: %w", ReleaseWorkflow, tag, opt.Repo, err)
	}
	for _, r := range page.Runs {
		if r.HeadBranch != tag {
			continue
		}
		out := WorkflowRun{Found: true, Ended: r.Status == "completed", URL: linkable(r.HTMLURL)}
		if out.Ended {
			out.Conclusion = r.Conclusion
		}
		return out, nil
	}
	return WorkflowRun{}, nil
}

// linkable is address when it is an https URL that can stand in a markdown
// link as it is, else "".
func linkable(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" || strings.ContainsAny(address, " <>()[]\\`") {
		return ""
	}
	return address
}
