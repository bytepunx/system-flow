// Package mcphttp serves flai's MCP server over Streamable HTTP on the host
// (ADR-0030). The tools, the rules, and the cursor are mcpserver's, the same
// as on stdio; this package decides only who may ask, under what name, and
// how many at once.
//
// A caller is bound or unbound (ADR-0348). A bound caller presents the
// credential flai serve made for its run and is served under that run's name,
// whatever it claims. An unbound caller presents the project's token and is
// served under the name it claims. The two never share an MCP server.
//
// Two revisions of the transport are served side by side, because the SDK
// serves them differently: up to 2025-11-25 a client initializes a session,
// which idles out and is capped; from 2026-07-28 there are no sessions and
// every request stands alone. The Mcp-Protocol-Version header says which.
package mcphttp

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// AgentHeader names the agent behind an unbound caller's session or
	// request; a bound caller's is ignored.
	AgentHeader = "X-Flai-Agent"
	// ClientTimeout is the per-server timeout the MCP file flai writes for
	// this server names, so that a call that does work runs past Claude
	// Code's 60 seconds; written in milliseconds (ADR-0258).
	ClientTimeout = 30 * time.Minute
	// ProjectKeyHeader names the project on every answer (ADR-0024, kept by
	// ADR-0030).
	ProjectKeyHeader = "X-Flai-Project-Key"
	// ProjectNameHeader carries the project's name, URI-encoded.
	ProjectNameHeader = "X-Flai-Project-Name"

	sessionHeader  = "Mcp-Session-Id"
	versionHeader  = "Mcp-Protocol-Version"
	sessionless    = "2026-07-28" // the first revision without sessions
	clientInfoMeta = "io.modelcontextprotocol/clientInfo"
	maxBody        = 4 << 20 // the SDK's own bound on a request body
	maxAgents      = 256     // servers kept by agent name before idle ones are dropped
)

// Options configure the handler. A caller with Token is unbound and named by
// what it claims; a caller with a credential Bind knows is bound to its run
// and named by it (ADR-0348).
type Options struct {
	Token       string // the project's bearer token; required
	ProjectKey  string
	ProjectName string
	// Bind is called with a bearer that is not Token, on every request. It
	// answers ok when the bearer is the credential of a run that is still
	// running, and agent is that run's name. Nil means only Token admits.
	Bind func(credential string) (agent string, ok bool)
	// NewServer builds the MCP server for an unbound agent name. It is called
	// once per name and revision; the server is shared by that agent's
	// sessions.
	NewServer func(agent string) *mcp.Server
	// NewBoundServer builds the MCP server for a bound agent name, as
	// NewServer does for an unbound one; when nil, NewServer builds it. Either
	// way a bound caller's server is kept apart from an unbound caller's of
	// the same name.
	NewBoundServer func(agent string) *mcp.Server
	MaxSessions    int           // sessions at once, default 16
	MaxInFlight    int           // requests at once, default 64
	Idle           time.Duration // a session with no request for this long ends, default 30m
	Logger         *slog.Logger
}

type ctxKey struct{}

// caller is who a request is served as: its name, and whether a run's
// credential bound it to that name.
type caller struct {
	agent string
	bound bool
}

type handler struct {
	opt       Options
	stateful  *pool
	stateless *pool
	sessions  http.Handler
	alone     http.Handler
	inFlight  chan struct{}
}

// pool keeps one server per caller: per agent name, bound and unbound apart.
type pool struct {
	mu      sync.Mutex
	build   func(caller) *mcp.Server
	servers map[caller]*mcp.Server
}

func (p *pool) get(c caller) *mcp.Server {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s, ok := p.servers[c]; ok {
		return s
	}
	if len(p.servers) >= maxAgents {
		for kept, s := range p.servers {
			if count(s) == 0 {
				delete(p.servers, kept)
			}
		}
	}
	s := p.build(c)
	p.servers[c] = s
	return s
}

// admits tells whether c may use a session opened by o: an unbound caller
// one an unbound caller opened, a bound caller one its own agent's run opened.
func (o caller) admits(c caller) bool {
	if o.bound != c.bound {
		return false
	}
	return !c.bound || o.agent == c.agent
}

// owner answers the caller whose server holds the session sid.
func (p *pool) owner(sid string) (caller, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for c, s := range p.servers {
		for ss := range s.Sessions() {
			if ss.ID() == sid {
				return c, true
			}
		}
	}
	return caller{}, false
}

func (p *pool) live() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, s := range p.servers {
		n += count(s)
	}
	return n
}

func count(s *mcp.Server) int {
	n := 0
	for range s.Sessions() {
		n++
	}
	return n
}

// Handler serves MCP at whatever path it is mounted on.
func Handler(opt Options) http.Handler {
	if opt.MaxSessions <= 0 {
		opt.MaxSessions = 16
	}
	if opt.MaxInFlight <= 0 {
		opt.MaxInFlight = 64
	}
	if opt.Idle <= 0 {
		opt.Idle = 30 * time.Minute
	}
	if opt.Logger == nil {
		opt.Logger = slog.New(slog.DiscardHandler)
	}
	build := func(c caller) *mcp.Server {
		if c.bound && opt.NewBoundServer != nil {
			return opt.NewBoundServer(c.agent)
		}
		return opt.NewServer(c.agent)
	}
	h := &handler{
		opt:       opt,
		stateful:  &pool{build: build, servers: map[caller]*mcp.Server{}},
		stateless: &pool{build: build, servers: map[caller]*mcp.Server{}},
		inFlight:  make(chan struct{}, opt.MaxInFlight),
	}
	pick := func(p *pool) func(*http.Request) *mcp.Server {
		return func(r *http.Request) *mcp.Server {
			c, _ := r.Context().Value(ctxKey{}).(caller)
			return p.get(c)
		}
	}
	// JSON answers, not event streams: nothing is sent while a call runs, and
	// a plain body is what a proxy and curl expect. The SDK's localhost
	// protection is off (ADR-0216): it refuses a loopback listener any Host
	// that is not loopback, such as host.docker.internal from a container,
	// and the page it guards against sends an Origin and has no token, which
	// ServeHTTP refuses before the SDK sees the request.
	h.sessions = mcp.NewStreamableHTTPHandler(pick(h.stateful), &mcp.StreamableHTTPOptions{JSONResponse: true, SessionTimeout: opt.Idle, Logger: opt.Logger, DisableLocalhostProtection: true})
	h.alone = mcp.NewStreamableHTTPHandler(pick(h.stateless), &mcp.StreamableHTTPOptions{JSONResponse: true, Stateless: true, Logger: opt.Logger, DisableLocalhostProtection: true})
	return h
}

// refuse answers r with status and message, and logs the refusal with the
// agent r names: the agent, never the token or any other header (S-0506).
func (h *handler) refuse(w http.ResponseWriter, r *http.Request, status int, message string) {
	h.opt.Logger.Warn("mcp request refused", "agent", SafeAgent(r.Header.Get(AgentHeader)), "method", r.Method, "status", status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": nil, "error": map[string]any{"code": -32000, "message": message}})
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(ProjectKeyHeader, h.opt.ProjectKey)
	w.Header().Set(ProjectNameHeader, url.PathEscape(h.opt.ProjectName))
	// An agent is not a browser. A page in one, on any site, must not reach
	// this server with a token it found or guessed, so an Origin is refused
	// before the token is looked at.
	if r.Header.Get("Origin") != "" {
		h.refuse(w, r, http.StatusForbidden, "requests from a browser are refused: this endpoint is for agents, which send no Origin header")
		return
	}
	c, ok := h.authenticate(r)
	if !ok {
		w.Header().Set("WWW-Authenticate", `Bearer realm="flai mcp"`)
		h.refuse(w, r, http.StatusUnauthorized, "send the token as Authorization: Bearer <token>; flai mcp token prints it")
		return
	}
	select {
	case h.inFlight <- struct{}{}:
		defer func() { <-h.inFlight }()
	default:
		h.refuse(w, r, http.StatusServiceUnavailable, "too many requests at once; try again shortly")
		return
	}

	alone := r.Header.Get(versionHeader) >= sessionless
	// A session answers only the kind of caller that opened it, and a bound
	// one only its run's agent, so that an unbound caller that learns a bound
	// session's ID does not reach the server built for it (ADR-0348).
	if sid := r.Header.Get(sessionHeader); !alone && sid != "" {
		if owner, ok := h.stateful.owner(sid); ok && !owner.admits(c) {
			h.refuse(w, r, http.StatusForbidden, "this session was opened by another caller; open one of your own")
			return
		}
	}
	// The limit bounds what sessions cost; two that open in the same instant
	// may both pass it, which is not worth a lock held across a request.
	opening := !alone && r.Method == http.MethodPost && r.Header.Get(sessionHeader) == ""
	if opening && h.stateful.live() >= h.opt.MaxSessions {
		h.refuse(w, r, http.StatusServiceUnavailable, "this server already has its limit of MCP sessions; end one with DELETE or wait for an idle one to expire")
		return
	}
	// A bound caller has its run's name already. An unbound one is named by
	// X-Flai-Agent, else, where a session opens or a request stands alone, by
	// the client's name in the body, else "agent".
	if !c.bound {
		c.agent = SafeAgent(r.Header.Get(AgentHeader))
		if alone || opening {
			if c.agent == "" && r.Method == http.MethodPost {
				c.agent = SafeAgent(clientName(w, r))
			}
			if c.agent == "" {
				c.agent = "agent"
			}
		}
	}
	r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, c))
	// The request's log lines name the caller and whether it is bound, and
	// carry no header's value, the token's and the credential's least.
	if opening {
		h.opt.Logger.Info("mcp session requested", "agent", c.agent, "bound", c.bound, "sessions", h.stateful.live())
	}
	h.opt.Logger.Debug("mcp request", "agent", c.agent, "bound", c.bound, "method", r.Method, "sessionless", alone)
	if alone {
		h.alone.ServeHTTP(w, r)
		return
	}
	h.sessions.ServeHTTP(w, r)
}

// authenticate tells who r's bearer is: unbound with the project's token,
// bound to a run with a credential Bind knows, else no one. Bind is asked on
// every request, a session's included, so a run's credential stops admitting
// once its run ends (ADR-0348).
func (h *handler) authenticate(r *http.Request) (caller, bool) {
	given, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	given = strings.TrimSpace(given)
	if !ok || given == "" {
		return caller{}, false
	}
	if h.opt.Token != "" && subtle.ConstantTimeCompare([]byte(given), []byte(h.opt.Token)) == 1 {
		return caller{}, true
	}
	if h.opt.Bind == nil {
		return caller{}, false
	}
	agent, ok := h.opt.Bind(given)
	agent = SafeAgent(agent)
	// A credential whose run has no name binds no one.
	if !ok || agent == "" {
		return caller{}, false
	}
	return caller{agent: agent, bound: true}, true
}

var unsafeAgent = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// SafeAgent makes a name fit for a thread entry and a cursor file.
func SafeAgent(s string) string {
	s = strings.Trim(unsafeAgent.ReplaceAllString(s, "-"), "-.")
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}

// clientName reads the client's name from the body and puts the body back:
// from initialize where there are sessions, else from the request's _meta.
func clientName(w http.ResponseWriter, r *http.Request) string {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	type message struct {
		Method string `json:"method"`
		Params struct {
			ClientInfo struct {
				Name string `json:"name"`
			} `json:"clientInfo"`
			Meta map[string]json.RawMessage `json:"_meta"`
		} `json:"params"`
	}
	var many []message
	if json.Unmarshal(body, &many) != nil {
		var one message
		if json.Unmarshal(body, &one) != nil {
			return ""
		}
		many = []message{one}
	}
	for _, m := range many {
		if m.Method == "initialize" && m.Params.ClientInfo.Name != "" {
			return m.Params.ClientInfo.Name
		}
		var info struct {
			Name string `json:"name"`
		}
		if raw, ok := m.Params.Meta[clientInfoMeta]; ok && json.Unmarshal(raw, &info) == nil && info.Name != "" {
			return info.Name
		}
	}
	return ""
}
