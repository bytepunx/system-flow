package selfupgrade

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runsServer answers every request with body and status, and keeps the last
// request made.
func runsServer(t *testing.T, status int, body string) (*httptest.Server, func() *http.Request) {
	t.Helper()
	var last *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = r
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, func() *http.Request { return last }
}

func runJSON(status, conclusion, address string) string {
	return fmt.Sprintf(`{"total_count":1,"workflow_runs":[{"head_branch":"flai/v1.136.2","status":%q,"conclusion":%s,"html_url":%q}]}`, status, conclusion, address)
}

const runPage = "https://github.com/o/r/actions/runs/7"

// S-1098: the newest run of a release tag's workflow says whether it ended,
// how, and where its page is.
func TestReleaseRunReadsTheRun(t *testing.T) {
	for name, c := range map[string]struct {
		body   string
		want   WorkflowRun
		passed bool
	}{
		"failed":      {runJSON("completed", `"failure"`, runPage), WorkflowRun{Found: true, Ended: true, Conclusion: "failure", URL: runPage}, false},
		"passed":      {runJSON("completed", `"success"`, runPage), WorkflowRun{Found: true, Ended: true, Conclusion: "success", URL: runPage}, true},
		"cancelled":   {runJSON("completed", `"cancelled"`, runPage), WorkflowRun{Found: true, Ended: true, Conclusion: "cancelled", URL: runPage}, false},
		"timed out":   {runJSON("completed", `"timed_out"`, runPage), WorkflowRun{Found: true, Ended: true, Conclusion: "timed_out", URL: runPage}, false},
		"queued":      {runJSON("queued", "null", runPage), WorkflowRun{Found: true, URL: runPage}, false},
		"running":     {runJSON("in_progress", "null", runPage), WorkflowRun{Found: true, URL: runPage}, false},
		"none":        {`{"total_count":0,"workflow_runs":[]}`, WorkflowRun{}, false},
		"another tag": {strings.Replace(runJSON("completed", `"failure"`, runPage), "1.136.2", "1.136.20", 1), WorkflowRun{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			srv, _ := runsServer(t, http.StatusOK, c.body)
			got, err := ReleaseRun(context.Background(), Options{Repo: "o/r", APIBase: srv.URL}, "1.136.2")
			if err != nil || got != c.want {
				t.Fatalf("ReleaseRun = %+v, %v; want %+v", got, err, c.want)
			}
			if got.Passed() != c.passed {
				t.Errorf("Passed = %v, want %v", got.Passed(), c.passed)
			}
		})
	}
}

// S-1098: the run's page goes into a thread as a link, so an address that is
// not a plain https URL is left out.
func TestReleaseRunLeavesOutAnAddressThatIsNotHTTPS(t *testing.T) {
	for _, address := range []string{"", "http://github.com/o/r/actions/runs/7", "javascript:alert(1)", "https://", "/o/r/actions/runs/7", "https://github.com/a) [b](https://x", "https://github.com/%zz"} {
		srv, _ := runsServer(t, http.StatusOK, runJSON("completed", `"failure"`, address))
		got, err := ReleaseRun(context.Background(), Options{Repo: "o/r", APIBase: srv.URL}, "1.136.2")
		if err != nil || !got.Found || got.URL != "" {
			t.Errorf("%q: ReleaseRun = %+v, %v; want the run with no address", address, got, err)
		}
	}
}

// S-1098: the request names the workflow, a push, and the tag, escaped, and
// carries the token when there is one.
func TestReleaseRunAsksForTheTagsPush(t *testing.T) {
	srv, last := runsServer(t, http.StatusOK, `{"workflow_runs":[]}`)
	for _, token := range []string{"", "tok"} {
		if _, err := ReleaseRun(context.Background(), Options{Repo: "o/r", APIBase: srv.URL, Token: token}, "v1.136.2"); err != nil {
			t.Fatal(err)
		}
		r := last()
		if r.URL.Path != "/repos/o/r/actions/workflows/release-flai.yml/runs" || r.URL.Query().Get("event") != "push" || !strings.Contains(r.URL.RawQuery, "branch=flai%2Fv1.136.2") {
			t.Errorf("asked %s", r.URL)
		}
		want := ""
		if token != "" {
			want = "Bearer tok"
		}
		if got := r.Header.Get("Authorization"); got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
	}
}

// S-1098: a run that cannot be read is an error naming the workflow and the
// tag, never a tag with no run.
func TestReleaseRunThatCannotBeRead(t *testing.T) {
	pauseFor(t, 0)
	refused := func(status int, body string) string {
		srv, _ := runsServer(t, status, body)
		return srv.URL
	}
	dropped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	t.Cleanup(dropped.Close)
	for name, c := range map[string]struct{ base, want string }{
		"not found":    {refused(http.StatusNotFound, `{"message":"Not Found"}`), "404"},
		"rate limited": {refused(http.StatusForbidden, `{"message":"API rate limit exceeded"}`), "rate limit"},
		"not JSON":     {refused(http.StatusOK, `<html>`), "decode"},
		"dropped":      {dropped.URL, "gave up after 3 attempts"},
	} {
		got, err := ReleaseRun(context.Background(), Options{Repo: "o/r", APIBase: c.base}, "1.136.2")
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "release-flai.yml") || !strings.Contains(err.Error(), "flai/v1.136.2") {
			t.Errorf("%s: err = %v, want one naming the workflow, the tag, and %q", name, err, c.want)
		}
		if got != (WorkflowRun{}) {
			t.Errorf("%s: a run beside the error: %+v", name, got)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReleaseRun(ctx, Options{Repo: "o/r", APIBase: dropped.URL}, "1.136.2"); !errors.Is(err, context.Canceled) {
		t.Errorf("an ended context: err = %v", err)
	}
}

// S-1098: the workflow is asked for by its file's name, so a rename of the
// file must change ReleaseWorkflow with it.
func TestTheReleaseWorkflowIsInTheTree(t *testing.T) {
	path := filepath.Join("..", "..", "..", ".github", "workflows", ReleaseWorkflow)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReleaseWorkflow names a file that is not in the tree: %v", err)
	}
	if !strings.Contains(string(data), `"`+TagPrefix+`*"`) {
		t.Errorf("%s does not run on %s* tags", path, TagPrefix)
	}
}
