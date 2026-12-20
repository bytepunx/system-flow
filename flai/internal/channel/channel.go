// Package channel is the host end of the connection between flai and the
// dashboard (ADR-0029). flai opens a WebSocket to the dashboard's agent
// endpoint and the two speak JSON-RPC 2.0 over it; the dashboard never
// connects to the host. Everything the dashboard can ask for is a named
// method in a table given to the client: there is no method that takes a
// command line, and none is added by the other side.
package channel

import (
	"context"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/perf"
)

// Protocol is the version both sides name in hello. Protocol 2 carries each
// side's release stamp (S-0237).
const Protocol = 2

// CloseHeld is the close code a dashboard refuses a flai with when the
// project it connected for is held there by another flai that answers
// (S-0184). A flai so refused waits HeldBackoff before it dials again.
const CloseHeld websocket.StatusCode = 4409

// ErrHeld is what a connection the dashboard closed with CloseHeld ends with.
var ErrHeld = errors.New("the dashboard refused this flai: another flai serves the project there and answers")

// CloseUnsigned is the close code either side refuses the other with when
// the release stamp it sent in hello is missing, does not verify, or names
// another component (ADR-0070, S-0237). The reason is UnsignedReason and the
// fault, such as "unsigned peer: missing stamp". A flai so refused, or that
// so refused its dashboard, waits HeldBackoff before it dials again.
const CloseUnsigned websocket.StatusCode = 4403

// UnsignedReason begins the reason of a close with CloseUnsigned.
const UnsignedReason = "unsigned peer"

// ErrUnsigned is what a connection that either side closed with
// CloseUnsigned ends with, wrapped in a *RefusedError that says which side
// refused and why.
var ErrUnsigned = errors.New(UnsignedReason)

// Who refused a connection as unsigned, in State.RefusedBy.
const (
	RefusedByDashboard = "dashboard" // the dashboard refused this flai
	RefusedByFlai      = "flai"      // this flai refused the dashboard
)

// RefusedError is a connection closed with CloseUnsigned.
type RefusedError struct {
	By     string // RefusedByDashboard or RefusedByFlai
	Reason string // the fault after "unsigned peer: ", or "unsigned" when the close gave none
	// PeerVersion is the dashboard's version when it named one.
	PeerVersion string
}

func (e *RefusedError) Error() string {
	if e.By == RefusedByFlai {
		return "flai refused the dashboard: " + UnsignedReason + ": " + e.Reason
	}
	return "the dashboard refused this flai: " + UnsignedReason + ": " + e.Reason
}

// Unwrap makes a refusal ErrUnsigned to errors.Is.
func (e *RefusedError) Unwrap() error { return ErrUnsigned }

// gateError is an attempt that Client.BeforeDial refused: it was not dialled.
type gateError struct{ reason string }

func (e *gateError) Error() string { return "flai refused the dashboard: " + e.reason }

// Release is a release stamp as hello carries it: the statement
// "<component> <version> <commit>" and its signature by the release key, in
// base64 (design/system/release-signing.md).
type Release struct {
	Statement string `json:"statement"`
	Signature string `json:"signature"`
}

// peerComponent is the component the dashboard's stamp must name.
const peerComponent = "flaiover"

// MaxMessage caps one message in either direction, where the dashboard's
// buffer for a flai command's output was (16 MiB).
const MaxMessage = 16 << 20

// Path is the dashboard's agent endpoint.
const Path = "/agent"

// JSON-RPC error codes used here.
const (
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternal       = -32603
	CodeUnknownProject = -32001
)

// Error is a JSON-RPC error object. Data carries what a caller can act on:
// the current version of a document that changed, the findings of a refusal.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *Error) Error() string { return e.Message }

// Project is what flai serves over one connection.
type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Root string `json:"-"`
}

type progressKey struct{}

// Progress sends the dashboard a step of the request being answered, as a
// $/progress notification carrying the request's ID. Outside a request (the
// CLI's flai hostapi, a test) it does nothing.
func Progress(ctx context.Context, value any) {
	if emit, ok := ctx.Value(progressKey{}).(func(any)); ok {
		emit(value)
	}
}

// WithProgress gives a context an emitter; flai hostapi uses it to print
// steps, and tests to collect them.
func WithProgress(ctx context.Context, emit func(any)) context.Context {
	return context.WithValue(ctx, progressKey{}, emit)
}

// Method answers one named request for a project. Params are data to be
// validated, never text to be executed.
type Method func(ctx context.Context, p Project, params json.RawMessage) (any, *Error)

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// State is what flai serve reports about one connection.
type State struct {
	URL       string `json:"url"`
	Connected bool   `json:"connected"`
	Since     string `json:"since,omitempty"`      // when the current connection was proven
	LastError string `json:"last_error,omitempty"` // why the last attempt ended
	Attempts  int    `json:"attempts"`             // connections that ended since the last proven one
	// RefusedBy says which side refused the other as unsigned at the last
	// attempt, RefusedByDashboard or RefusedByFlai, and RefusedReason why:
	// "missing stamp", "invalid signature", "wrong component <name>", or
	// "unsigned" when the dashboard's close said no more. A refusal by
	// Client.BeforeDial is RefusedByFlai with the gate's error as the reason
	// (S-0238). Both are cleared once a connection is proven or an attempt
	// ends otherwise (S-0237).
	RefusedBy     string `json:"refused_by,omitempty"`
	RefusedReason string `json:"refused_reason,omitempty"`
	// PeerVersion is the dashboard's version, from its stamp or its answer to
	// hello, when it named one; PeerSigned says whether the connected
	// dashboard's stamp verified.
	PeerVersion string `json:"peer_version,omitempty"`
	PeerSigned  bool   `json:"peer_signed,omitempty"`
	// Unsigned are the sides of the open connection that have no release
	// stamp, UnsignedFlai then UnsignedDashboard: this flai whenever it has
	// none, as the dashboard's allowance let it through, and the dashboard
	// when Client.AllowUnsigned admitted it without one; none for a signed
	// pair, and cleared when the connection ends (S-0239).
	Unsigned []string `json:"unsigned,omitempty"`
}

// The sides of a connection State.Unsigned names.
const (
	UnsignedFlai      = "flai"      // this flai is a development build: it has no stamp of its own
	UnsignedDashboard = "dashboard" // the dashboard sent no stamp
)

// Client keeps one connection to one dashboard alive.
type Client struct {
	URL     string // http(s)://host:port of the dashboard
	Key     []byte // the agent credential; never sent, only proven
	Project Project
	Methods map[string]Method
	Version string
	Logger  *slog.Logger
	// Kind is said in hello: empty for a project, KindCandidate for a
	// repository offered for import (S-0098).
	Kind string
	// Release is this flai's release stamp, sent in hello; the zero value, a
	// development build's, sends none (S-0237).
	Release Release
	// ReleaseKeys verify the dashboard's release stamp; buildinfo.ReleaseKeys()
	// when nil. Tests give keys they generate.
	ReleaseKeys []*ecdsa.PublicKey
	// AllowUnsigned is asked at each attempt whether a dashboard that sends no
	// release stamp is admitted; nil, the default, refuses it. A stamp that
	// does not verify or names another component is refused either way. See
	// refuses.
	AllowUnsigned func() bool
	// BeforeDial, when set, is asked before every dial, reconnections
	// included; an error refuses the attempt without a dial (S-0238).
	BeforeDial func(ctx context.Context) error

	// Tests shorten these.
	MaxBytes   int // cap on one message, MaxMessage when zero
	PingEvery  time.Duration
	MinBackoff time.Duration
	MaxBackoff time.Duration
	// HeldBackoff is how long a flai the dashboard refused with CloseHeld,
	// that either side refused with CloseUnsigned, or whose BeforeDial
	// refused, waits before it tries again; a minute when zero.
	HeldBackoff time.Duration
	Now         func() time.Time
	// Slow is how long a request may take before its "request answered"
	// event is logged at info; perf.Slow() when zero (S-0152).
	Slow time.Duration

	mu     sync.Mutex
	state  State
	notify func(method string, params any) error // set while a proven connection is open
	// A draining client answers no new request, saying why, and counts the
	// requests in flight down to idle, which closes when none is left.
	draining bool
	drainWhy string
	active   int
	idle     chan struct{}
	// writing, when set, is called with each message once the connection's
	// write lock is held, before the write: a test holds the lock with it.
	writing func(message)
}

// Drain refuses every request from now on, saying why, and waits until the
// requests in flight are answered or ctx ends; it returns how many were left
// unanswered. A draining client does not dial again once its connection ends.
func (c *Client) Drain(ctx context.Context, why string) int {
	c.mu.Lock()
	if !c.draining {
		c.draining, c.drainWhy = true, why
	}
	if c.active == 0 {
		c.mu.Unlock()
		return 0
	}
	if c.idle == nil {
		c.idle = make(chan struct{})
	}
	idle := c.idle
	c.mu.Unlock()
	select {
	case <-idle:
		return 0
	case <-ctx.Done():
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.active
	}
}

// begin counts a request in, or returns the refusal to answer it with while
// the client drains.
func (c *Client) begin() *Error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.draining {
		return &Error{Code: CodeUnknownProject, Message: fmt.Sprintf("flai no longer serves project %q: %s", c.Project.Key, c.drainWhy)}
	}
	c.active++
	return nil
}

// end counts an answered request out.
func (c *Client) end() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.active--
	if c.active == 0 && c.idle != nil {
		close(c.idle)
		c.idle = nil
	}
}

func (c *Client) isDraining() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.draining
}

// Notify sends a notification to the dashboard when one is connected, and
// reports whether it was sent. Nothing is queued for a dashboard that is
// not there: it asks again for what it shows when flai returns.
func (c *Client) Notify(method string, params any) bool {
	c.mu.Lock()
	send := c.notify
	c.mu.Unlock()
	if send == nil {
		return false
	}
	return send(method, params) == nil
}

func (c *Client) defaults() {
	if c.MaxBytes <= 0 {
		c.MaxBytes = MaxMessage
	}
	if c.PingEvery <= 0 {
		c.PingEvery = 4 * time.Second
	}
	if c.MinBackoff <= 0 {
		c.MinBackoff = 250 * time.Millisecond
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = 4 * time.Second
	}
	if c.HeldBackoff <= 0 {
		c.HeldBackoff = time.Minute
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	if c.Slow <= 0 {
		c.Slow = perf.Slow()
	}
	if c.Logger == nil {
		c.Logger = slog.New(slog.DiscardHandler)
	}
	if c.ReleaseKeys == nil {
		// Without keys no stamp verifies, so every dashboard is refused.
		keys, err := buildinfo.ReleaseKeys()
		if err != nil {
			c.Logger.Error("release keys unreadable; every dashboard will be refused", "component", "channel", "url", c.URL, "project", c.Project.Key, "err", err.Error())
		}
		c.ReleaseKeys = keys
	}
}

// allowsUnsigned is AllowUnsigned's answer for this attempt, false when nil.
func (c *Client) allowsUnsigned() bool {
	return c.AllowUnsigned != nil && c.AllowUnsigned()
}

// refuses is the one place that decides whether the dashboard's checked
// stamp closes the connection: every stamp that is not signed, except a
// missing one when allow, the attempt's allowance, admits it.
func refuses(p buildinfo.PeerStamp, allow bool) bool {
	switch p.State {
	case buildinfo.StampSigned:
		return false
	case buildinfo.StampMissing:
		return !allow
	}
	return true
}

// unsignedSides are the sides of a proven connection that have no stamp:
// this flai whenever it has none, whatever allow says, since the dashboard's
// allowance let it through; the dashboard when it sent none, which only
// allow, this side's allowance, admits.
func (c *Client) unsignedSides(allow bool, peer buildinfo.PeerStamp) []string {
	var out []string
	if c.Release == (Release{}) {
		out = append(out, UnsignedFlai)
	}
	if allow && peer.State == buildinfo.StampMissing {
		out = append(out, UnsignedDashboard)
	}
	return out
}

// State reports the connection as it is now.
func (c *Client) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *Client) setState(f func(*State)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f(&c.state)
}

// Run connects and serves until ctx ends, reconnecting with backoff and
// jitter. A connection that held for a while resets the backoff. One the
// dashboard refused because another flai holds the project waits
// HeldBackoff instead (S-0184), and so does one that either side refused as
// unsigned (S-0237) or that BeforeDial refused (S-0238).
func (c *Client) Run(ctx context.Context) {
	c.defaults()
	c.setState(func(s *State) { s.URL = c.URL })
	backoff := c.MinBackoff
	lastLogged := "\x00"
	for ctx.Err() == nil && !c.isDraining() {
		started := c.Now()
		err := c.attempt(ctx)
		held := errors.Is(err, ErrHeld)
		var refused *RefusedError
		unsigned := errors.As(err, &refused)
		var gated *gateError
		gate := errors.As(err, &gated)
		// Only the attempt sets Since, so it reads the same here as when the
		// attempt ended.
		if c.State().Since != "" {
			// a refusal after a proven connection is a new one, said again
			lastLogged = "\x00"
		}
		// The attempt's end is logged before the state publishes it, so a
		// reader that sees the state finds the line written (S-0389).
		stopping := ctx.Err() != nil || c.isDraining()
		wait := jitter(backoff)
		switch {
		case stopping:
			// ending: nothing to say and nothing to wait for
		case held:
			wait = jitter(c.HeldBackoff)
			if msg := errText(err); msg != lastLogged {
				lastLogged = msg
				c.Logger.Warn("dashboard refused this flai: another flai holds the project", "component", "channel", "url", c.URL, "project", c.Project.Key, "retry_after", c.HeldBackoff.String())
			}
		case unsigned:
			wait = jitter(c.HeldBackoff)
			// said once per refusal, not at every retry that meets the same one
			if msg := errText(err) + "\x00" + refused.PeerVersion; msg != lastLogged {
				lastLogged = msg
				c.Logger.Error("connection refused as unsigned", "component", "channel", "url", c.URL, "project", c.Project.Key,
					"refused_by", refused.By, "reason", refused.Reason, "peer_version", refused.PeerVersion, "retry_after", c.HeldBackoff.String())
			}
		case gate:
			wait = jitter(c.HeldBackoff)
			// Said once per refusal. An attempt the gate passes logs its own end
			// under other words, so a refusal after it is said again.
			if msg := errText(err); msg != lastLogged {
				lastLogged = msg
				c.Logger.Error("flai refused to dial the dashboard", "component", "channel", "url", c.URL, "project", c.Project.Key,
					"reason", gated.reason, "retry_after", c.HeldBackoff.String())
			}
		default:
			if c.Now().Sub(started) > 2*c.MaxBackoff {
				backoff = c.MinBackoff
				wait = jitter(backoff)
			}
			// A dashboard that is down, or an image from before the channel, fails
			// the same way every few seconds: say it once, not every time.
			if msg := errText(err); msg != lastLogged {
				lastLogged = msg
				c.Logger.Info("dashboard connection ended; retrying until it answers", "component", "channel", "url", c.URL, "project", c.Project.Key, "err", msg)
			}
			if backoff *= 2; backoff > c.MaxBackoff {
				backoff = c.MaxBackoff
			}
		}
		c.setState(func(s *State) {
			s.Connected, s.Since, s.Attempts, s.Unsigned = false, "", s.Attempts+1, nil
			if err != nil {
				s.LastError = err.Error()
			}
			if held || unsigned || gate {
				s.LastError += "; trying again in " + c.HeldBackoff.String()
			}
			switch {
			case unsigned:
				s.RefusedBy, s.RefusedReason, s.PeerVersion, s.PeerSigned = refused.By, refused.Reason, refused.PeerVersion, false
			case gate:
				// not dialled, so nothing was heard from the dashboard
				s.RefusedBy, s.RefusedReason, s.PeerVersion, s.PeerSigned = RefusedByFlai, gated.reason, "", false
			default:
				// the refusal was the last attempt's; this one ended otherwise
				s.RefusedBy, s.RefusedReason = "", ""
			}
		})
		if stopping {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// attempt asks BeforeDial, when set, and dials and serves only when it
// passes, with the allowance AllowUnsigned gives now.
func (c *Client) attempt(ctx context.Context) error {
	if c.BeforeDial != nil {
		if err := c.BeforeDial(ctx); err != nil {
			return &gateError{reason: err.Error()}
		}
	}
	return c.serveOnce(ctx, c.allowsUnsigned())
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// jitter spreads d over [d/2, d) so that several clients do not return together.
func jitter(d time.Duration) time.Duration {
	half := int64(d / 2)
	if half <= 0 {
		return d
	}
	n, err := rand.Int(rand.Reader, big.NewInt(half))
	if err != nil {
		return d
	}
	return time.Duration(half + n.Int64())
}

func wsURL(base string) (string, error) {
	switch {
	case strings.HasPrefix(base, "http://"):
		return "ws://" + strings.TrimSuffix(strings.TrimPrefix(base, "http://"), "/") + Path, nil
	case strings.HasPrefix(base, "https://"):
		return "wss://" + strings.TrimSuffix(strings.TrimPrefix(base, "https://"), "/") + Path, nil
	}
	return "", fmt.Errorf("dashboard address %q is not http or https", base)
}

// Proof is HMAC-SHA256(key, role|first|second) in hex. The role keeps one
// side's proof from being replayed as the other's.
func Proof(key []byte, role, first, second string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(role + "|" + first + "|" + second))
	return hex.EncodeToString(m.Sum(nil))
}

func nonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type helloParams struct {
	Protocol int     `json:"protocol"`
	Nonce    string  `json:"nonce"`
	Flai     string  `json:"flai"`
	Project  Project `json:"project"`
	// Methods are what this flai offers, so that a dashboard newer than the
	// flai that serves it can say what is missing instead of failing page by page.
	Methods []string `json:"methods"`
	// Kind is empty for a project, and KindCandidate for a repository offered
	// for import (S-0098), which answers only the import methods.
	Kind string `json:"kind,omitempty"`
	// Release is this flai's release stamp, absent for a development build.
	Release *Release `json:"release,omitempty"`
}

// KindCandidate marks a connection for a repository that is not a system-flow
// project yet, which the board offers to import (S-0098).
const KindCandidate = "candidate"

type helloResult struct {
	Nonce     string `json:"nonce"`
	Proof     string `json:"proof"`
	Dashboard string `json:"dashboard,omitempty"`
	// Release is the dashboard's release stamp; a dashboard of protocol 1
	// sends none, and is refused as unsigned.
	Release *Release `json:"release,omitempty"`
}

// dashboardRefusal reads a close with CloseUnsigned from the dashboard as its
// refusal of this flai, with the fault its reason gives; nil for any other end.
func dashboardRefusal(err error) *RefusedError {
	var ce websocket.CloseError
	if !errors.As(err, &ce) || ce.Code != CloseUnsigned {
		return nil
	}
	reason := "unsigned"
	if fault, ok := strings.CutPrefix(ce.Reason, UnsignedReason+": "); ok && fault != "" {
		reason = fault
	}
	return &RefusedError{By: RefusedByDashboard, Reason: reason}
}

// checkDashboard verifies the release stamp in the dashboard's answer to
// hello, and returns the refusal to close with when refuses says so under
// allow, the attempt's allowance.
func (c *Client) checkDashboard(hr helloResult, allow bool) (buildinfo.PeerStamp, *RefusedError) {
	var stamp Release
	if hr.Release != nil {
		stamp = *hr.Release
	}
	p := buildinfo.VerifyPeerStamp(stamp.Statement, stamp.Signature, peerComponent, c.ReleaseKeys)
	if !refuses(p, allow) {
		return p, nil
	}
	reason := string(p.Fault)
	if p.Fault == buildinfo.PeerWrongComponent {
		reason += " " + p.Component
	}
	return p, &RefusedError{By: RefusedByFlai, Reason: reason, PeerVersion: peerVersion(p, hr)}
}

// peerVersion is the version the dashboard's stamp names, or else the one
// its answer to hello does.
func peerVersion(p buildinfo.PeerStamp, hr helloResult) string {
	if p.Version != "" {
		return p.Version
	}
	return hr.Dashboard
}

// serveOnce dials, proves, and serves requests until the connection ends;
// allow admits a dashboard that sends no stamp.
func (c *Client) serveOnce(ctx context.Context, allow bool) error {
	u, err := wsURL(c.URL)
	if err != nil {
		return err
	}
	dialCtx, cancelDial := context.WithTimeout(ctx, 10*time.Second)
	conn, resp, err := websocket.Dial(dialCtx, u, &websocket.DialOptions{
		HTTPHeader: http.Header{"X-Flai-Agent": {"flai/" + c.Version}},
	})
	cancelDial()
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return err
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(int64(c.MaxBytes))

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wmu sync.Mutex
	send := func(m message) error {
		m.JSONRPC = "2.0"
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		if len(b) > c.MaxBytes {
			return fmt.Errorf("an answer of %d bytes is over the %d byte cap", len(b), c.MaxBytes)
		}
		wmu.Lock()
		defer wmu.Unlock()
		if c.writing != nil {
			c.writing(m)
		}
		wctx, done := context.WithTimeout(ctx, 30*time.Second)
		defer done()
		return conn.Write(wctx, websocket.MessageText, b)
	}

	// hello: flai's nonce out, the dashboard's nonce and proof back.
	mine := nonce()
	names := make([]string, 0, len(c.Methods))
	for name := range c.Methods {
		names = append(names, name)
	}
	sort.Strings(names)
	hp := helloParams{Protocol: Protocol, Nonce: mine, Flai: c.Version, Project: c.Project, Methods: names, Kind: c.Kind}
	if c.Release != (Release{}) {
		hp.Release = &c.Release
	}
	params, _ := json.Marshal(hp)
	if err := send(message{ID: json.RawMessage(`"hello"`), Method: "hello", Params: params}); err != nil {
		return err
	}
	hctx, hdone := context.WithTimeout(ctx, 10*time.Second)
	_, data, err := conn.Read(hctx)
	hdone()
	if refused := dashboardRefusal(err); refused != nil {
		return refused
	}
	if err != nil {
		return fmt.Errorf("no answer to hello: %w", err)
	}
	var ans message
	if err := json.Unmarshal(data, &ans); err != nil || string(ans.ID) != `"hello"` {
		return errors.New("the first message back was not the answer to hello")
	}
	if ans.Error != nil {
		return fmt.Errorf("the dashboard refused hello: %s", ans.Error.Message)
	}
	var hr helloResult
	if err := json.Unmarshal(ans.Result, &hr); err != nil || hr.Nonce == "" {
		return errors.New("the answer to hello has no nonce")
	}
	if !hmac.Equal([]byte(hr.Proof), []byte(Proof(c.Key, "dashboard", mine, hr.Nonce))) {
		_ = conn.Close(websocket.StatusPolicyViolation, "not my dashboard")
		return errors.New("the dashboard did not prove it holds the agent credential; is something else listening on this port?")
	}
	// The dashboard's stamp is checked before this flai proves itself: an
	// unsigned dashboard is told nothing more (S-0237).
	peer, refused := c.checkDashboard(hr, allow)
	if refused != nil {
		_ = conn.Close(CloseUnsigned, UnsignedReason+": "+refused.Reason)
		return refused
	}
	proof, _ := json.Marshal(map[string]string{"proof": Proof(c.Key, "flai", hr.Nonce, mine)})
	if err := send(message{Method: "hello.prove", Params: proof}); err != nil {
		return err
	}
	unsigned := c.unsignedSides(allow, peer)
	// The connection is logged before the state publishes it, so a reader that
	// sees it connected finds the lines written (S-0389).
	c.Logger.Info("connected to the dashboard", "component", "channel", "url", c.URL, "project", c.Project.Key, "dashboard", hr.Dashboard)
	if len(unsigned) > 0 {
		// said once for each connection proven, never for a signed pair (S-0239)
		c.Logger.Warn("connection allowed unsigned", "component", "channel", "url", c.URL, "project", c.Project.Key, "unsigned", unsigned)
	}
	c.setState(func(s *State) {
		s.Connected, s.Since, s.LastError = true, c.Now().UTC().Format(time.RFC3339), ""
		s.RefusedBy, s.RefusedReason = "", ""
		s.PeerVersion, s.PeerSigned = peerVersion(peer, hr), peer.State == buildinfo.StampSigned
		s.Unsigned = unsigned
	})
	c.mu.Lock()
	c.notify = func(method string, params any) error {
		b, err := json.Marshal(params)
		if err != nil {
			return err
		}
		return send(message{Method: method, Params: b})
	}
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.notify = nil
		c.mu.Unlock()
	}()
	c.setState(func(s *State) { s.Attempts = 0 })

	// A dashboard that stops answering pings is gone, however open the socket looks.
	go func() {
		t := time.NewTicker(c.PingEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				pctx, done := context.WithTimeout(ctx, c.PingEvery)
				err := conn.Ping(pctx)
				done()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()

	var inflight sync.Map // request id -> cancel
	for {
		_, data, err := conn.Read(ctx)
		if websocket.CloseStatus(err) == CloseHeld {
			return ErrHeld
		}
		if refused := dashboardRefusal(err); refused != nil {
			return refused
		}
		if err != nil {
			return err
		}
		var m message
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		switch {
		case m.Method == "$/cancel":
			var p struct {
				ID json.RawMessage `json:"id"`
			}
			if json.Unmarshal(m.Params, &p) == nil {
				if stop, ok := inflight.Load(string(p.ID)); ok {
					stop.(context.CancelFunc)()
				}
			}
		case m.Method != "" && m.ID != nil:
			if refused := c.begin(); refused != nil {
				if err := send(message{ID: m.ID, Error: refused}); err != nil {
					return err
				}
				continue
			}
			rctx, stop := context.WithCancel(ctx)
			id := m.ID
			rctx = WithProgress(rctx, func(value any) {
				if b, err := json.Marshal(map[string]any{"id": id, "value": value}); err == nil {
					_ = send(message{Method: "$/progress", Params: b})
				}
			})
			inflight.Store(string(m.ID), stop)
			go func(m message) {
				// counted out once its answer is sent, so that a drain waits for the answer
				defer func() { stop(); inflight.Delete(string(m.ID)); c.end() }()
				// timed from here, after the message was read, until the answer
				// is ready to write (duration_ms); the write, the wait for the
				// connection's write lock included, is timed apart (send_ms)
				tctx, rec := perf.StartAt(rctx, c.Now)
				out := message{ID: m.ID}
				res, rerr := c.call(tctx, m)
				if rerr != nil {
					out.Error = rerr
				} else {
					done := perf.Track(tctx, "encode")
					b, err := json.Marshal(res)
					done()
					if err != nil {
						out.Error = &Error{Code: CodeInternal, Message: err.Error()}
					} else {
						out.Result = b
					}
				}
				answered := perf.Answered{Transport: "channel", Method: m.Method, Project: c.Project.Key, Bytes: len(out.Result)}
				if out.Error != nil {
					answered.Err = out.Error.Message
				}
				ready := rec.Elapsed()
				serr := send(out)
				answered.Sent, answered.Send = true, rec.Elapsed()-ready
				if serr != nil {
					// logged with the answer's own error, if it had one
					answered.Err = strings.TrimPrefix(answered.Err+"; ", "; ") + "the answer was not sent: " + serr.Error()
				}
				rec.Log(c.Logger, answered, c.Slow)
				if serr != nil && out.Error == nil {
					_ = send(message{ID: m.ID, Error: &Error{Code: CodeInternal, Message: serr.Error()}})
				}
			}(m)
		}
	}
}

// call finds the method and checks the project before anything runs.
// project in a call's params is the channel's project key alone, which the
// dashboard stamps on every call. The channel checks it and then removes it
// from the params before dispatch, so a method never sees it, one that
// decodes strictly does not refuse it, and no method may take a parameter
// of that name (I-0163, I-0507).
func (c *Client) call(ctx context.Context, m message) (any, *Error) {
	method, ok := c.Methods[m.Method]
	if !ok {
		return nil, &Error{Code: CodeMethodNotFound, Message: "flai offers no method " + m.Method}
	}
	var obj map[string]json.RawMessage
	var project string
	if len(m.Params) > 0 {
		if err := json.Unmarshal(m.Params, &obj); err != nil {
			return nil, &Error{Code: CodeInvalidParams, Message: "params must be an object"}
		}
		if raw, ok := obj["project"]; ok {
			if err := json.Unmarshal(raw, &project); err != nil {
				return nil, &Error{Code: CodeInvalidParams, Message: "project must be a string"}
			}
		}
	}
	if project != c.Project.Key {
		return nil, &Error{Code: CodeUnknownProject, Message: fmt.Sprintf("this flai does not serve project %q on this connection", project)}
	}
	params := m.Params
	if obj != nil {
		delete(obj, "project")
		out, err := json.Marshal(obj)
		if err != nil {
			return nil, &Error{Code: CodeInternal, Message: "params: " + err.Error()}
		}
		params = out
	}
	return method(ctx, c.Project, params)
}
