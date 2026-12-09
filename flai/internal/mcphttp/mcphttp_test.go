package mcphttp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const token = "test-token"

// whoami answers with the name the server was built for, which is all these
// tests need of a server: the tools themselves are mcpserver's.
func newServer(agent string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "flai", Version: "test"}, nil)
	mcp.AddTool(s, &mcp.Tool{Name: "whoami", Description: "the agent's name"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: agent}}}, nil, nil
	})
	return s
}

func lab(t *testing.T, o Options) *httptest.Server {
	t.Helper()
	o.Token, o.ProjectKey, o.ProjectName = token, "lab", "the lab"
	if o.NewServer == nil {
		o.NewServer = newServer
	}
	srv := httptest.NewServer(Handler(o))
	t.Cleanup(srv.Close)
	return srv
}

type reply struct {
	status  int
	header  http.Header
	body    string
	message struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
}

func send(t *testing.T, method, url, body string, headers map[string]string) reply {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	for k, v := range headers {
		switch {
		case k == "Host":
			req.Host = v // net/http sends req.Host, never a Host header
		case v == "":
			req.Header.Del(k)
		default:
			req.Header.Set(k, v)
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, _ := io.ReadAll(res.Body)
	r := reply{status: res.StatusCode, header: res.Header, body: string(data)}
	_ = json.Unmarshal(data, &r.message)
	return r
}

func initialize(name string) string {
	return `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"` + name + `","version":"1"}}}`
}

const (
	initialized = `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	whoami      = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`
)

// open starts a session and returns its ID.
func open(t *testing.T, url, client string, headers map[string]string) string {
	t.Helper()
	r := send(t, "POST", url, initialize(client), headers)
	sid := r.header.Get(sessionHeader)
	if r.status != 200 || sid == "" {
		t.Fatalf("initialize: %d %s", r.status, r.body)
	}
	if r := send(t, "POST", url, initialized, map[string]string{sessionHeader: sid}); r.status != 202 {
		t.Fatalf("initialized: %d %s", r.status, r.body)
	}
	return sid
}

func TestSessions(t *testing.T) {
	srv := lab(t, Options{})
	sid := open(t, srv.URL, "Claude Code (test)", nil)
	r := send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: sid})
	if r.status != 200 || !strings.Contains(r.body, `"Claude-Code-test"`) {
		t.Errorf("the client's name, made safe, names the agent: %d %s", r.status, r.body)
	}
	if !strings.HasPrefix(r.header.Get("Content-Type"), "application/json") {
		t.Errorf("answers are JSON, not an event stream: %s", r.header.Get("Content-Type"))
	}
	if r.header.Get(ProjectKeyHeader) != "lab" || r.header.Get(ProjectNameHeader) != "the%20lab" {
		t.Errorf("every answer names its project: %v", r.header)
	}

	named := open(t, srv.URL, "whatever", map[string]string{AgentHeader: "builder/1"})
	if r := send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: named}); !strings.Contains(r.body, `"builder-1"`) {
		t.Errorf("X-Flai-Agent comes first: %s", r.body)
	}
	// the first session is still its own agent
	if r := send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: sid}); !strings.Contains(r.body, `"Claude-Code-test"`) {
		t.Errorf("sessions keep their names apart: %s", r.body)
	}

	if r := send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: "nope"}); r.status != 404 {
		t.Errorf("an unknown session is 404, and the client starts again: %d %s", r.status, r.body)
	}
	if r := send(t, "DELETE", srv.URL, "", map[string]string{sessionHeader: sid}); r.status != 204 {
		t.Errorf("DELETE ends a session: %d %s", r.status, r.body)
	}
	if r := send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: sid}); r.status != 404 {
		t.Errorf("an ended session is gone: %d", r.status)
	}
}

func TestRefusals(t *testing.T) {
	srv := lab(t, Options{})
	for name, c := range map[string]struct {
		headers map[string]string
		status  int
		says    string
	}{
		"no token":    {map[string]string{"Authorization": ""}, 401, "flai mcp token"},
		"wrong token": {map[string]string{"Authorization": "Bearer nope"}, 401, "Bearer"},
		"not bearer":  {map[string]string{"Authorization": "Basic " + token}, 401, "Bearer"},
		"a browser":   {map[string]string{"Origin": "http://127.0.0.1"}, 403, "agents"},
	} {
		r := send(t, "POST", srv.URL, initialize("x"), c.headers)
		if r.status != c.status || r.message.Error == nil || !strings.Contains(r.message.Error.Message, c.says) {
			t.Errorf("%s: %d %s", name, r.status, r.body)
		}
		if r.header.Get(ProjectKeyHeader) != "lab" {
			t.Errorf("%s: a refusal names the project too", name)
		}
	}
	if r := send(t, "POST", srv.URL, initialize("x"), map[string]string{"Authorization": ""}); r.header.Get("WWW-Authenticate") == "" {
		t.Error("401 says how to authenticate")
	}
}

// I-0213: an agent in a container dials the host by a name such as
// host.docker.internal, which reaches a loopback listener with a Host that is
// not loopback. The SDK refused it with 403 invalid Host header; the token is
// the gate, so it is served in both revisions, and refused without the token.
func TestAForeignHostWithTheTokenIsServed(t *testing.T) {
	srv := lab(t, Options{})
	foreign := "host.docker.internal:4243"
	r := send(t, "POST", srv.URL, initialize("x"), map[string]string{"Host": foreign})
	sid := r.header.Get(sessionHeader)
	if r.status != 200 || sid == "" {
		t.Fatalf("a session opens whatever Host the request names: %d %s", r.status, r.body)
	}
	if r := send(t, "POST", srv.URL, initialized, map[string]string{"Host": foreign, sessionHeader: sid}); r.status != 202 {
		t.Fatalf("initialized: %d %s", r.status, r.body)
	}
	if r := send(t, "POST", srv.URL, whoami, map[string]string{"Host": foreign, sessionHeader: sid}); r.status != 200 || !strings.Contains(r.body, `"x"`) {
		t.Errorf("a call in the session is served: %d %s", r.status, r.body)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "sdk client", Version: "1"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: srv.URL, HTTPClient: &http.Client{Transport: bearer{agent: "boxed", host: foreign}}, DisableStandaloneSSE: true}
	cs, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("the revision with no sessions connects: %v", err)
	}
	defer func() { _ = cs.Close() }()
	if res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "whoami"}); err != nil {
		t.Errorf("a request with no session is served: %v", err)
	} else if text, _ := res.Content[0].(*mcp.TextContent); text == nil || text.Text != "boxed" {
		t.Errorf("agent: %+v", res.Content[0])
	}
	if r := send(t, "POST", srv.URL, initialize("x"), map[string]string{"Host": foreign, "Authorization": ""}); r.status != 401 {
		t.Errorf("without the token it is refused still: %d %s", r.status, r.body)
	}
	if r := send(t, "POST", srv.URL, initialize("x"), map[string]string{"Host": foreign, "Origin": "http://" + foreign}); r.status != 403 || !strings.Contains(r.body, "agents") {
		t.Errorf("a browser is refused still, by flai: %d %s", r.status, r.body)
	}
}

func TestSessionCapAndIdle(t *testing.T) {
	srv := lab(t, Options{MaxSessions: 2, Idle: 300 * time.Millisecond})
	a := open(t, srv.URL, "a", nil)
	open(t, srv.URL, "b", nil)
	r := send(t, "POST", srv.URL, initialize("c"), nil)
	if r.status != 503 || !strings.Contains(r.body, "limit of MCP sessions") {
		t.Fatalf("a third session is refused: %d %s", r.status, r.body)
	}
	if r := send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: a}); r.status != 200 {
		t.Errorf("the sessions there are still work: %d", r.status)
	}
	if r := send(t, "DELETE", srv.URL, "", map[string]string{sessionHeader: a}); r.status != 204 {
		t.Fatalf("delete: %d", r.status)
	}
	open(t, srv.URL, "c", nil) // room again
	// both remaining sessions idle out, and there is room for two more
	deadline := time.Now().Add(5 * time.Second)
	for {
		if r := send(t, "POST", srv.URL, initialize("d"), nil); r.status == 200 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("idle sessions never expired")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestInFlightCap(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	o := Options{MaxInFlight: 1}
	o.Token = token
	o.NewServer = func(string) *mcp.Server {
		s := mcp.NewServer(&mcp.Implementation{Name: "flai", Version: "test"}, nil)
		mcp.AddTool(s, &mcp.Tool{Name: "whoami"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
			started <- struct{}{}
			<-release
			return &mcp.CallToolResult{}, nil, nil
		})
		return s
	}
	srv := httptest.NewServer(Handler(o))
	defer srv.Close()
	sid := open(t, srv.URL, "a", nil)
	done := make(chan reply, 1)
	go func() { done <- send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: sid}) }()
	<-started
	if r := send(t, "POST", srv.URL, whoami, map[string]string{sessionHeader: sid}); r.status != 503 {
		t.Errorf("a request beyond the limit is refused, not queued: %d %s", r.status, r.body)
	}
	close(release)
	if r := <-done; r.status != 200 {
		t.Errorf("the held request finishes: %d %s", r.status, r.body)
	}
}

// S-0506: a request's log lines, served or refused, name the agent from
// X-Flai-Agent, the session's opening and a call in it alike, and none
// carries the bearer token, the right one or a wrong one.
func TestARequestsLogNamesTheAgentAndNeverTheToken(t *testing.T) {
	var logs bytes.Buffer
	srv := lab(t, Options{Logger: slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	named := map[string]string{AgentHeader: "agent-S-0506"}
	sid := open(t, srv.URL, "whatever", named)
	if r := send(t, "POST", srv.URL, whoami, map[string]string{AgentHeader: "agent-S-0506", sessionHeader: sid}); r.status != 200 {
		t.Fatalf("a call in the session: %d %s", r.status, r.body)
	}
	const wrong = "wrong-token-sentinel"
	if r := send(t, "POST", srv.URL, initialize("x"), map[string]string{AgentHeader: "intruder", "Authorization": "Bearer " + wrong}); r.status != 401 {
		t.Fatalf("a wrong token: %d %s", r.status, r.body)
	}
	served, refused := 0, 0
	for line := range strings.Lines(logs.String()) {
		var e struct {
			Msg    string `json:"msg"`
			Agent  string `json:"agent"`
			Status int    `json:"status"`
		}
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("a log line that is not JSON: %s", line)
		}
		switch {
		case e.Agent == "agent-S-0506":
			served++
		case e.Agent == "intruder" && e.Status == 401:
			refused++
		}
	}
	if served < 3 || refused != 1 {
		t.Errorf("the request lines name the agent: %d served, %d refused:\n%s", served, refused, logs.String())
	}
	for _, secret := range []string{token, wrong} {
		if strings.Contains(logs.String(), secret) {
			t.Errorf("the log carries the token %q:\n%s", secret, logs.String())
		}
	}
}

// bearer adds what an agent's configuration adds: the token, or the run's
// credential in its place, and its name, and, for an agent in a container,
// the name it dials the host by.
type bearer struct{ agent, host, credential string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if b.credential != "" {
		r.Header.Set("Authorization", "Bearer "+b.credential)
	} else {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if b.agent != "" {
		r.Header.Set(AgentHeader, b.agent)
	}
	if b.host != "" {
		r.Host = b.host
	}
	return http.DefaultTransport.RoundTrip(r)
}

// The SDK's client speaks the newest revision it knows unless told otherwise:
// 2026-07-28, with no sessions. Both it and the revision before are served.
func TestBothRevisionsWithTheSDKClient(t *testing.T) {
	srv := lab(t, Options{})
	for name, c := range map[string]struct {
		version string
		agent   string
		want    string
		session bool
	}{
		"2026-07-28, named by header":   {"", "builder", "builder", false},
		"2026-07-28, named by client":   {"", "", "sdk-client", false},
		"2025-11-25, a session, header": {"2025-11-25", "builder", "builder", true},
		"2025-11-25, a session, client": {"2025-11-25", "", "sdk-client", true},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			client := mcp.NewClient(&mcp.Implementation{Name: "sdk client", Version: "1"}, nil)
			transport := &mcp.StreamableClientTransport{Endpoint: srv.URL, HTTPClient: &http.Client{Transport: bearer{agent: c.agent}}, DisableStandaloneSSE: true}
			cs, err := client.Connect(ctx, transport, &mcp.ClientSessionOptions{ProtocolVersion: c.version})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = cs.Close() }()
			if got := cs.InitializeResult().ProtocolVersion; (c.version != "" && got != c.version) || (c.version == "" && got < sessionless) {
				t.Errorf("negotiated %s", got)
			}
			if (cs.ID() != "") != c.session {
				t.Errorf("session ID %q", cs.ID())
			}
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "whoami"})
			if err != nil {
				t.Fatal(err)
			}
			if text, _ := res.Content[0].(*mcp.TextContent); text == nil || text.Text != c.want {
				t.Errorf("agent: %+v", res.Content[0])
			}
		})
	}
}

// fleet stands in for the runs flai serve records: each running run's agent
// by its credential's hash, as agents.json keeps it (ADR-0348).
type fleet struct {
	mu   sync.Mutex
	runs map[string]string
}

// start records a run of agent and returns the credential it is handed.
func (f *fleet) start(t *testing.T, agent string) string {
	t.Helper()
	c, err := NewCredential()
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.runs == nil {
		f.runs = map[string]string{}
	}
	f.runs[CredentialHash(c)] = agent
	return c
}

// end ends the run credential was handed to.
func (f *fleet) end(credential string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.runs, CredentialHash(credential))
}

func (f *fleet) bind(credential string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	agent, ok := f.runs[CredentialHash(credential)]
	return agent, ok
}

// built records the servers built, each as "bound" or "unbound" and its name,
// which is also what its whoami answers.
type built struct {
	mu    sync.Mutex
	names []string
}

func (b *built) by(kind string) func(string) *mcp.Server {
	return func(agent string) *mcp.Server {
		b.mu.Lock()
		b.names = append(b.names, kind+" "+agent)
		b.mu.Unlock()
		return newServer(kind + " " + agent)
	}
}

func (b *built) list() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.names)
}

// boundLab is lab with runs that bind their callers.
func boundLab(t *testing.T, o Options) (*httptest.Server, *fleet, *built) {
	t.Helper()
	f, b := &fleet{}, &built{}
	o.Bind, o.NewServer, o.NewBoundServer = f.bind, b.by("unbound"), b.by("bound")
	return lab(t, o), f, b
}

// revisions are the two the server serves, by the version an SDK client asks
// for: the newest it knows, with no sessions, and the one before, with them.
var revisions = map[string]string{"2026-07-28": "", "2025-11-25": "2025-11-25"}

// connect opens an SDK client of version over b.
func connect(t *testing.T, url, version string, b bearer) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "sdk client", Version: "1"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: url, HTTPClient: &http.Client{Transport: b}, DisableStandaloneSSE: true}
	cs, err := client.Connect(ctx, transport, &mcp.ClientSessionOptions{ProtocolVersion: version})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// whoamiOf answers what the server behind cs says it was built for.
func whoamiOf(cs *mcp.ClientSession) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "whoami"})
	if err != nil {
		return "", err
	}
	if text, _ := res.Content[0].(*mcp.TextContent); text != nil {
		return text.Text, nil
	}
	return "", nil
}

// I-0416: a caller with its run's credential is served as that run, whatever
// X-Flai-Agent or its client's name claims, and by a server NewServer never
// built.
func TestABoundCallerIsServedAsItsRunWhateverItClaims(t *testing.T) {
	for name, version := range revisions {
		t.Run(name, func(t *testing.T) {
			srv, f, b := boundLab(t, Options{})
			cred := f.start(t, "agent-S-0001")
			cs := connect(t, srv.URL, version, bearer{agent: "orchestrator", credential: cred})
			if got, err := whoamiOf(cs); err != nil || got != "bound agent-S-0001" {
				t.Errorf("served as %q, %v; want its run's agent, bound", got, err)
			}
			for _, n := range b.list() {
				if n != "bound agent-S-0001" {
					t.Errorf("a server built for a bound caller: %s", n)
				}
			}
		})
	}
}

// The project token's caller is served under the name it claims, the
// orchestrator's included, and never by a bound server.
func TestTheProjectTokensCallerIsServedUnboundUnderTheNameItClaims(t *testing.T) {
	for name, version := range revisions {
		t.Run(name, func(t *testing.T) {
			srv, _, b := boundLab(t, Options{})
			cs := connect(t, srv.URL, version, bearer{agent: "orchestrator"})
			if got, err := whoamiOf(cs); err != nil || got != "unbound orchestrator" {
				t.Errorf("served as %q, %v; want the name it claims, unbound", got, err)
			}
			for _, n := range b.list() {
				if n != "unbound orchestrator" {
					t.Errorf("a server built for an unbound caller: %s", n)
				}
			}
		})
	}
}

func TestABoundAndAnUnboundCallerOfOneNameGetTwoServers(t *testing.T) {
	for name, version := range revisions {
		t.Run(name, func(t *testing.T) {
			srv, f, b := boundLab(t, Options{})
			cred := f.start(t, "agent-S-0001")
			bound := connect(t, srv.URL, version, bearer{credential: cred})
			unbound := connect(t, srv.URL, version, bearer{agent: "agent-S-0001"})
			for _, c := range []struct {
				cs   *mcp.ClientSession
				want string
			}{{bound, "bound agent-S-0001"}, {unbound, "unbound agent-S-0001"}, {bound, "bound agent-S-0001"}} {
				if got, err := whoamiOf(c.cs); err != nil || got != c.want {
					t.Errorf("served as %q, %v; want %q", got, err, c.want)
				}
			}
			if got := b.list(); len(got) != 2 {
				t.Errorf("one server each, bound and unbound: %v", got)
			}
		})
	}
}

// I-0416: the server kept a caller's server, and the role it was built with,
// after the run it was named for had ended. A run's credential is checked on
// every request, a session's included, and refused once its run ends.
func TestARunsCredentialIsRefusedOnceItsRunEnds(t *testing.T) {
	srv, f, _ := boundLab(t, Options{})
	unknown, err := NewCredential()
	if err != nil {
		t.Fatal(err)
	}
	if r := send(t, "POST", srv.URL, initialize("x"), map[string]string{"Authorization": "Bearer " + unknown}); r.status != 401 || r.header.Get("WWW-Authenticate") == "" {
		t.Errorf("a credential no run holds is refused: %d %s", r.status, r.body)
	}

	cred := f.start(t, "orchestrator")
	auth := map[string]string{"Authorization": "Bearer " + cred}
	r := send(t, "POST", srv.URL, initialize("x"), auth)
	sid := r.header.Get(sessionHeader)
	if r.status != 200 || sid == "" {
		t.Fatalf("initialize: %d %s", r.status, r.body)
	}
	auth[sessionHeader] = sid
	if r := send(t, "POST", srv.URL, initialized, auth); r.status != 202 {
		t.Fatalf("initialized: %d %s", r.status, r.body)
	}
	if r := send(t, "POST", srv.URL, whoami, auth); r.status != 200 || !strings.Contains(r.body, `"bound orchestrator"`) {
		t.Fatalf("a call while the run runs: %d %s", r.status, r.body)
	}
	f.end(cred)
	if r := send(t, "POST", srv.URL, whoami, auth); r.status != 401 || r.message.Error == nil || !strings.Contains(r.message.Error.Message, "Bearer") {
		t.Errorf("a call in the session once its run has ended is refused: %d %s", r.status, r.body)
	}

	cred = f.start(t, "orchestrator")
	cs := connect(t, srv.URL, "", bearer{credential: cred})
	if got, err := whoamiOf(cs); err != nil || got != "bound orchestrator" {
		t.Fatalf("a request standing alone while the run runs: %q, %v", got, err)
	}
	f.end(cred)
	if got, err := whoamiOf(cs); err == nil {
		t.Errorf("a request standing alone once its run has ended is refused: served as %q", got)
	}
}

// ADR-0348: an unbound caller never reaches a bound caller's server, not even
// with its session's ID, and a run's credential reaches no other run's.
func TestASessionAnswersOnlyTheCallerThatOpenedIt(t *testing.T) {
	srv, f, _ := boundLab(t, Options{})
	cred := f.start(t, "orchestrator")
	auth := map[string]string{"Authorization": "Bearer " + cred}
	r := send(t, "POST", srv.URL, initialize("x"), auth)
	sid := r.header.Get(sessionHeader)
	if r.status != 200 || sid == "" {
		t.Fatalf("initialize: %d %s", r.status, r.body)
	}
	auth[sessionHeader] = sid
	if r := send(t, "POST", srv.URL, initialized, auth); r.status != 202 {
		t.Fatalf("initialized: %d %s", r.status, r.body)
	}
	other := f.start(t, "agent-S-0001")
	for name, headers := range map[string]map[string]string{
		"the project token": {AgentHeader: "orchestrator", sessionHeader: sid},
		"another run's":     {"Authorization": "Bearer " + other, sessionHeader: sid},
	} {
		if r := send(t, "POST", srv.URL, whoami, headers); r.status != 403 || strings.Contains(r.body, "bound orchestrator") {
			t.Errorf("%s in a bound session is refused: %d %s", name, r.status, r.body)
		}
	}
	if r := send(t, "POST", srv.URL, whoami, auth); r.status != 200 || !strings.Contains(r.body, `"bound orchestrator"`) {
		t.Errorf("the run that opened it is served still: %d %s", r.status, r.body)
	}
	unbound := open(t, srv.URL, "x", map[string]string{AgentHeader: "agent-S-0001"})
	if r := send(t, "POST", srv.URL, whoami, map[string]string{"Authorization": "Bearer " + other, sessionHeader: unbound}); r.status != 403 {
		t.Errorf("a run's credential in an unbound session is refused: %d %s", r.status, r.body)
	}
}

// ADR-0348: a request's log lines say whether its caller is bound, and none
// carries a run's credential or its hash, served or refused.
func TestALogSaysACallerIsBoundAndNeverCarriesItsCredential(t *testing.T) {
	var logs bytes.Buffer
	srv, f, _ := boundLab(t, Options{Logger: slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	cred := f.start(t, "agent-S-0001")
	auth := map[string]string{"Authorization": "Bearer " + cred, AgentHeader: "orchestrator"}
	r := send(t, "POST", srv.URL, initialize("orchestrator"), auth)
	sid := r.header.Get(sessionHeader)
	if r.status != 200 || sid == "" {
		t.Fatalf("initialize: %d %s", r.status, r.body)
	}
	auth[sessionHeader] = sid
	if r := send(t, "POST", srv.URL, whoami, auth); r.status != 200 {
		t.Fatalf("a call in the session: %d %s", r.status, r.body)
	}
	if got, err := whoamiOf(connect(t, srv.URL, "", bearer{agent: "orchestrator", credential: cred})); err != nil || got != "bound agent-S-0001" {
		t.Fatalf("a request standing alone: %q, %v", got, err)
	}
	open(t, srv.URL, "x", map[string]string{AgentHeader: "orchestrator"})
	f.end(cred)
	if r := send(t, "POST", srv.URL, whoami, auth); r.status != 401 {
		t.Fatalf("a call once the run has ended: %d %s", r.status, r.body)
	}
	bound, unbound := 0, 0
	for line := range strings.Lines(logs.String()) {
		var e struct {
			Agent string `json:"agent"`
			Bound *bool  `json:"bound"`
		}
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("a log line that is not JSON: %s", line)
		}
		switch {
		case e.Bound == nil:
		case *e.Bound && e.Agent == "agent-S-0001":
			bound++
		case *e.Bound:
			t.Errorf("a bound line names another agent: %s", line)
		default:
			unbound++
		}
	}
	if bound < 3 || unbound < 1 {
		t.Errorf("the request lines say who is bound: %d bound, %d unbound:\n%s", bound, unbound, logs.String())
	}
	for _, secret := range []string{cred, strings.TrimPrefix(cred, "flai-run-"), CredentialHash(cred)} {
		if strings.Contains(logs.String(), secret) {
			t.Errorf("the log carries %q:\n%s", secret, logs.String())
		}
	}
}
