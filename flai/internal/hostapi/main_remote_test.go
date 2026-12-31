package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
)

func init() {
	coverWrites(writeCover{
		table:   func() map[string]spec { return mainRemoteSpecs(nil) },
		good:    map[string]goodCall{methodMainRemote: {params: `{"url":"https://example.test/quay.git","request_id":"req-00000001"}`}},
		refused: map[string][]string{methodMainRemote: {`{"url":"--upload-pack=x","request_id":"req-00000001"}`, `{"url":"ext::sh -c x","request_id":"req-00000001"}`, `{"request_id":"req-00000001"}`, `{"url":"https://example.test/quay.git"}`}},
	})
}

// quayURL is the URL the tests add an origin at; without has git read c's bare
// repository for it.
const quayURL = "https://example.test/quay.git"

// without is a clone with no remote, whose git reads its bare repository for
// quayURL.
func without(t *testing.T) *clone {
	t.Helper()
	c := realClone(t)
	c.git("remote", "remove", "origin")
	c.git("config", "url."+c.origin+".insteadOf", quayURL)
	return c
}

// S-1096: main.remote adds the project's origin and has main track its main,
// journalled under push; it pushes nothing.
func TestMainRemoteAddsTheOrigin(t *testing.T) {
	c := without(t)
	c.git("commit", "-q", "--allow-empty", "-m", "not pushed")
	theirs := gitIn(t, c.origin, "rev-parse", "main")
	var got MainRemoteAdded
	if e := c.call(methodMainRemote, map[string]any{"url": " " + quayURL + " "}, &got); e != nil {
		t.Fatal(e)
	}
	if want := (MainRemoteAdded{MainRemote: MainRemote{Name: "origin", URL: quayURL}, Tracks: "origin/main"}); got != want {
		t.Errorf("answered %+v, want %+v", got, want)
	}
	if up := c.git("rev-parse", "--abbrev-ref", "main@{upstream}"); up != "origin/main" {
		t.Errorf("main tracks %q", up)
	}
	if now := gitIn(t, c.origin, "rev-parse", "main"); now != theirs {
		t.Errorf("the remote's main went from %s to %s", theirs, now)
	}
	if len(c.journal) != 1 || c.journal[0].Action != ActionPush || c.journal[0].Detail != "Added origin at "+quayURL+", and main tracks origin/main" {
		t.Errorf("journalled %+v", c.journal)
	}

	// a second is refused, naming the one that is there
	c.git("remote", "set-url", "origin", "https://olive:s3cret@example.test/r.git")
	e := c.call(methodMainRemote, map[string]any{"url": quayURL}, nil)
	if data := refusedAs(t, e, MainRemoteThere); data["url"] != "https://example.test/r.git" || strings.Contains(e.Message, "s3cret") {
		t.Errorf("refused with %q and %v", e.Message, data)
	}
}

// S-1096: an origin with no commits yet is added, and main tracks nothing.
func TestMainRemoteAddsAnEmptyOrigin(t *testing.T) {
	c := without(t)
	empty := filepath.Join(t.TempDir(), "empty.git")
	gitIn(t, c.root, "init", "-q", "--bare", empty)
	c.git("config", "url."+empty+".insteadOf", "git@example.test:empty.git")
	var got MainRemoteAdded
	if e := c.call(methodMainRemote, map[string]any{"url": "git@example.test:empty.git"}, &got); e != nil || got.Tracks != "" {
		t.Errorf("answered %+v %+v", got, e)
	}
	if c.git("remote") != "origin" || !strings.HasSuffix(c.journal[0].Detail, "which has no branch for main to track yet") {
		t.Errorf("the remotes are %q, journalled %+v", c.git("remote"), c.journal)
	}
}

// S-1096: a URL git cannot read adds no remote.
func TestMainRemoteAddsNothingItCannotRead(t *testing.T) {
	c := without(t)
	c.git("config", "url."+filepath.Join(c.root, "gone")+"/.insteadOf", "ssh://git@example.test/gone/")
	e := c.call(methodMainRemote, map[string]any{"url": "ssh://git@example.test/gone/r.git"}, nil)
	refusedAs(t, e, MainRemoteUnreadable)
	if !strings.HasPrefix(e.Message, "nothing was added: ") || c.git("remote") != "" {
		t.Errorf("refused with %q, and the remotes are %q", e.Message, c.git("remote"))
	}
}

// remoteGitFake is git that answers the first command holding each key as
// given and records what it is asked.
type remoteGitFake struct {
	stashGit
	fails map[string]string
	slow  string
}

func (g *remoteGitFake) Run(dir, name string, args ...string) (string, error) {
	line := strings.Join(args, " ")
	g.asked = append(g.asked, line)
	if g.slow != "" && strings.Contains(line, g.slow) {
		time.Sleep(50 * time.Millisecond)
	}
	for on, says := range g.fails {
		if strings.Contains(line, on) {
			return says, errors.New("exit status 128")
		}
	}
	for on, says := range g.answers {
		if strings.Contains(line, on) {
			return says, nil
		}
	}
	return "", nil
}

// S-1096: git's credentials refused, and a remote that does not answer, add
// nothing; a fetch that fails once the remote is added takes it away again.
// The words hold no credential git repeats.
func TestMainRemoteSaysWhyItAddedNothing(t *testing.T) {
	refs := map[string]string{"for-each-ref": "refs/heads/main *"}
	none := map[string]string{"get-url": "error: No such remote 'origin'"}
	for _, k := range []struct {
		name    string
		g       *remoteGitFake
		says    string
		removed bool
	}{
		{"credentials refused", &remoteGitFake{stashGit: stashGit{answers: refs}, fails: map[string]string{"get-url": none["get-url"], "ls-remote": "remote: no\nfatal: Authentication failed for 'https://olive:s3cret@example.test/quay.git/'"}}, "Authentication failed for 'https://example.test/quay.git/'", false},
		{"a fetch that fails", &remoteGitFake{stashGit: stashGit{answers: refs}, fails: map[string]string{"get-url": none["get-url"], "fetch": "fatal: the remote end hung up"}}, "the remote end hung up", true},
	} {
		_, e := addOrigin(k.g, "/srv/quay", quayURL)
		refusedAs(t, e, MainRemoteUnreadable)
		if !strings.Contains(e.Message, k.says) || strings.Contains(e.Message, "s3cret") {
			t.Errorf("%s: refused with %q, want %q in it", k.name, e.Message, k.says)
		}
		if added := slices.Contains(k.g.asked, "remote add origin "+quayURL); added != k.removed || slices.Contains(k.g.asked, "remote remove origin") != k.removed {
			t.Errorf("%s: git was asked %q", k.name, k.g.asked)
		}
	}
}

// S-1096: a tag of the clone that the new origin has at another commit is kept
// and holds back nothing.
func TestMainRemoteWithATagTheOriginHasElsewhere(t *testing.T) {
	const clash = " ! [rejected]        latest     -> latest  (would clobber existing tag)"
	g := &remoteGitFake{stashGit: stashGit{answers: map[string]string{"for-each-ref": "refs/heads/main *", "refs/remotes/origin/main": "0a1b2c3d"}}, fails: map[string]string{"get-url": "error: No such remote 'origin'", "fetch": clash}}
	res, e := addOrigin(g, "/srv/quay", quayURL)
	if e != nil || slices.Contains(g.asked, "remote remove origin") || !strings.Contains(string(res.(Written).Data), `"tracks":"origin/main"`) {
		t.Errorf("answered %+v %+v, and git was asked %q", res, e, g.asked)
	}
}

func TestRemoteGitWaitsNoLongerThanItMay(t *testing.T) {
	defer func(d time.Duration) { mainFetchTimeout = d }(mainFetchTimeout)
	mainFetchTimeout = time.Millisecond
	if _, err := remoteGit(&remoteGitFake{slow: "fetch"}, "/srv/quay", "fetch", "origin"); err == nil || !strings.Contains(err.Error(), "did not answer within 1ms") {
		t.Errorf("a remote that does not answer: %v", err)
	}
}

// S-1096: a URL of another transport, one that begins as a flag, and one that
// holds a secret are refused before git is asked, and neither the refusal nor
// the journal repeats it; push off refuses any.
func TestMainRemoteRefusesAURLThatIsNotOne(t *testing.T) {
	c := &clone{t: t, root: t.TempDir()}
	for i, at := range []any{
		"", " ", 7, "ext::sh -c touch% /tmp/s3cret", "ext::s3cret", "ext::https://example.test/s3cret", "fd::17", "file:///srv/s3cret", "/srv/s3cret", "http://example.test/s3cret.git", "git://example.test/s3cret",
		"--upload-pack=s3cret", "-s3cret@example.test:r", "ssh://-oProxyCommand=s3cret/r", "ssh://-s3cret@example.test/r", "git@-oProxyCommand=s3cret:r", "git@example.test:-s3cret",
		"https://olive:s3cret@example.test/r.git", "https://s3cret@example.test/r.git", "ssh://git:s3cret@example.test/r.git", "https://example.test/r.git?token=s3cret", "https://example.test/r.git#s3cret",
		"https://example.test", "https:///r.git", "https://example.test/r.git\nhttps://s3cret", "https://example.test/%zz-s3cret",
	} {
		g := &stashGit{}
		m := methodsFrom(mainRemoteSpecs(func(context.Context) execx.Runner { return g }), nil, time.Now, c.host())[methodMainRemote]
		raw, _ := json.Marshal(map[string]any{"url": at, "request_id": fmt.Sprintf("req-%08d", i)})
		_, e := m(t.Context(), c.project(), raw)
		if e == nil || e.Code != channel.CodeInvalidParams || len(g.asked) != 0 {
			t.Errorf("%q: %+v, and git was asked %q", at, e, g.asked)
			continue
		}
		if strings.Contains(e.Message, "s3cret") {
			t.Errorf("%q: the refusal repeats it: %s", at, e.Message)
		}
	}
	if len(c.journal) != 0 {
		t.Errorf("journalled %+v", c.journal)
	}
	for _, at := range []string{quayURL, "ssh://git@example.test:2222/o/r.git", "ssh://example.test/r", "git@example.test:o/r.git"} {
		if e := remoteURL(at); e != nil {
			t.Errorf("%q is refused: %s", at, e.Message)
		}
	}
	c.off = true
	if e := c.call(methodMainRemote, map[string]any{"url": quayURL}, nil); e == nil || e.Code != Disabled {
		t.Errorf("with push off: %+v", e)
	}
}
