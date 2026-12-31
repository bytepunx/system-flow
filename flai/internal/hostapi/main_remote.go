package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// main.remote (S-1096, ADR-0429) adds the project's origin at url, an https
// or ssh URL or git's user@host:path, once git could read its branches there,
// then fetches it and has main track its branch of the same name when there
// is one. It pushes nothing, and answers a MainRemoteAdded. A URL that names
// another transport, which may run a command, that begins as a flag does, or
// that holds a password or a token is refused before git is asked, and the
// words never repeat it. It is under the push host action, since it says where
// a publish goes. No action names it: a button cannot supply the URL.
const methodMainRemote = "main.remote"

// MainRemoteAdded is main.remote's answer.
type MainRemoteAdded struct {
	MainRemote
	// Tracks is the remote-tracking branch main tracks now, "" when origin has
	// no branch of its name.
	Tracks string `json:"tracks"`
}

// MainRemoteRefusal is the data of main.remote's refusal.
type MainRemoteRefusal struct {
	// Reason is one of the MainRemote* reasons.
	Reason string `json:"reason"`
	// URL is the origin's that is there, without credentials.
	URL string `json:"url,omitempty"`
}

// Why main.remote added nothing.
const (
	MainRemoteThere      = "has_origin" // the project has an origin
	MainRemoteUnreadable = "unreadable" // git could not read the URL
)

func init() {
	registerWrites(func(_ func() time.Time, git gitFor) map[string]spec { return mainRemoteSpecs(git) })
}

// mainRemoteSpecs are main.remote's table, with git from git.
func mainRemoteSpecs(git gitFor) map[string]spec {
	return map[string]spec{
		methodMainRemote: {
			action:   ActionPush,
			describe: describeMainRemote,
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				at, e := mainRemoteAsk(raw)
				return []string{at}, "", e
			},
			do: func(ctx context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
				at, e := mainRemoteAsk(raw)
				if e != nil {
					return nil, e
				}
				return addOrigin(git(ctx), p.Root, at)
			},
		},
	}
}

// mainRemoteAsk is the URL main.remote's params give, checked.
func mainRemoteAsk(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		URL string `json:"url"`
	}](raw)
	if e != nil {
		return "", e
	}
	at := strings.TrimSpace(in.URL)
	return at, remoteURL(at)
}

// scpURL is git's short form of an ssh URL: user@host:path.
var scpURL = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*@[A-Za-z0-9][A-Za-z0-9.-]*:[^:\s-]\S*$`)

// remoteURL refuses at unless it is a URL main.remote adds. Its words never
// repeat at, which may hold a secret.
func remoteURL(at string) *channel.Error {
	const forms = "give an https:// or ssh:// URL, or user@host:path"
	if at == "" || strings.ContainsFunc(at, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) {
		return bad("url is the URL of the project's repository on its forge, on one line and with no space: %s", forms)
	}
	if !strings.Contains(at, "://") {
		if !scpURL.MatchString(at) {
			return bad("url is not one flai adds as a remote: %s", forms)
		}
		return nil
	}
	u, err := url.Parse(at)
	if err != nil || (u.Scheme != "https" && u.Scheme != "ssh") {
		return bad("url is not one flai adds as a remote, since another transport may run a command on the host: %s", forms)
	}
	if u.Hostname() == "" || strings.HasPrefix(u.Hostname(), "-") || strings.HasPrefix(u.User.Username(), "-") || strings.Trim(u.Path, "/") == "" {
		return bad("url names no repository on a host: %s", forms)
	}
	_, password := u.User.Password()
	if password || (u.Scheme == "https" && u.User != nil) || u.RawQuery != "" || u.Fragment != "" {
		return bad("url holds a name, a password, or a token, which git would keep in the project's configuration: give it without, and let the host's git credentials sign in")
	}
	return nil
}

// addOrigin adds origin at the checked URL at to the clone at root, refusing
// as main.remote does.
func addOrigin(r execx.Runner, root, at string) (any, *channel.Error) {
	p, err := storygit.ReadProjectMain(r, root)
	if err != nil {
		return nil, failed(errors.New(hostRelative(root, err.Error())))
	}
	if there, err := r.Run(root, "git", "remote", "get-url", "origin"); err == nil {
		shown := shownURL(strings.TrimSpace(there))
		return nil, &channel.Error{Code: Refused, Message: "nothing was added: the project has the origin " + shown + " already", Data: MainRemoteRefusal{Reason: MainRemoteThere, URL: shown}}
	}
	unreadable := func(err error) *channel.Error {
		return &channel.Error{Code: Refused, Message: fmt.Sprintf("nothing was added: git could not read %s (%s). Check the URL, and that the host's git credentials may read it", at, hostRelative(root, err.Error())), Data: MainRemoteRefusal{Reason: MainRemoteUnreadable}}
	}
	if _, err := remoteGit(r, root, "ls-remote", "--heads", "--", at); err != nil {
		return nil, unreadable(err)
	}
	if out, err := r.Run(root, "git", "remote", "add", "origin", at); err != nil {
		return nil, mainGitFailed(root, "add the remote", errors.New(gitSaid(out, err)))
	}
	defer release.ForgetRemote(root)
	if _, err := fetchAll(r, root, "origin"); err != nil {
		if out, rerr := r.Run(root, "git", "remote", "remove", "origin"); rerr != nil {
			return nil, mainGitFailed(root, "fetch from the origin just added ("+err.Error()+"), nor take it away again", errors.New(gitSaid(out, rerr)))
		}
		return nil, unreadable(err)
	}
	added := MainRemoteAdded{MainRemote: MainRemote{Name: "origin", URL: at}}
	if _, ok := headOf(r, root, "origin/"+p.Main); ok && p.Main != "" {
		if out, err := r.Run(root, "git", "branch", "--quiet", "--set-upstream-to=origin/"+p.Main, p.Main); err != nil {
			return nil, mainGitFailed(root, "have "+p.Main+" track origin's, which was added", errors.New(gitSaid(out, err)))
		}
		added.Tracks = "origin/" + p.Main
	}
	return written(added)
}

// errNoAnswer is a remote that did not answer in time.
var errNoAnswer = errors.New("it did not answer")

// remoteGit runs git with args, which reach a remote, in the clone at root,
// and gives its output. A failure is what git said, with no credentials of a
// URL, or that it did not answer within mainFetchTimeout: git is then left to
// finish on its own.
func remoteGit(r execx.Runner, root string, args ...string) (string, error) {
	type result struct {
		out string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := r.Run(root, "git", args...)
		ch <- result{out, err}
	}()
	select {
	case res := <-ch:
		if res.err != nil {
			return res.out, errors.New(gitSaid(res.out, res.err))
		}
		return res.out, nil
	case <-time.After(mainFetchTimeout):
		return "", fmt.Errorf("%w within %s", errNoAnswer, mainFetchTimeout)
	}
}

// describeMainRemote says for the journal, and the run record, what was added.
func describeMainRemote(res any, err *channel.Error) (outcome, detail string) {
	if err != nil {
		return describe(res, err)
	}
	w, _ := res.(Written)
	var a MainRemoteAdded
	_ = json.Unmarshal(w.Data, &a)
	detail = "Added " + a.Name + " at " + a.URL
	if a.Tracks == "" {
		return "done", detail + ", which has no branch for main to track yet"
	}
	return "done", detail + ", and main tracks " + a.Tracks
}
