package hostapi

import (
	"context"
	"encoding/json"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/config"
)

// The host's reminder channel, set from the dashboard (S-1041) as flai serve
// notify set and clear set it in a shell (S-0498, ADR-0205). The webhook's
// URL may carry a secret in its path or query, such as an ntfy topic or a
// token, and the shell command may carry one in its arguments, so neither
// value leaves the write it is given in: the journal names each as
// redactedValue, the answer is the channel as ShowNotify shows it, and
// settings.get's host block gives the same.

// redactedValue stands in the journal, and in any message, for the URL or
// the command a settings.notify call was given.
const redactedValue = "<redacted>"

// NotifyShown is the host's reminder channel with no secret in it: whether a
// webhook is set and its scheme and host alone, and whether a shell command
// is set and the base name of the program it runs alone.
type NotifyShown struct {
	URLSet         bool   `json:"url_set"`
	URLHost        string `json:"url_host"`
	CommandSet     bool   `json:"command_set"`
	CommandProgram string `json:"command_program"`
}

// ShowNotify is the channel n as the dashboard is shown it, with no secret in it.
func ShowNotify(n config.Notify) NotifyShown {
	return NotifyShown{URLSet: n.URL != "", URLHost: notifyURLHost(n.URL),
		CommandSet: n.Command != "", CommandProgram: notifyProgram(n.Command)}
}

// notifyURLHost is a webhook's scheme and host, such as https://ntfy.sh, with
// its port if it names one, never its user, path, query, or fragment; "" for
// none, or for a URL that names no scheme or host.
func notifyURLHost(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// notifyProgram is the base name of the program a shell command runs: its
// first word that is not an assignment such as TOKEN=x, which may hold a
// secret; "" for none.
func notifyProgram(command string) string {
	for _, word := range strings.Fields(command) {
		if !strings.Contains(word, "=") {
			return path.Base(word)
		}
	}
	return ""
}

// notifyChange is what settings.notify is asked: url, command, or both, to
// set what is given and leave the other, or clear true to remove the channel.
type notifyChange struct {
	URL     *string `json:"url"`
	Command *string `json:"command"`
	Clear   bool    `json:"clear"`
}

// notifyArgs is settings.notify's command line, flai serve notify set with
// --url and --command for what is given, or flai serve notify clear, with
// each value replaced by redactedValue when redact is true, for the journal.
// It refuses neither given, clear with either, a blank value, and a URL that
// is not an absolute http or https URL with a host, by the rule the host
// configuration applies, so that the rule lives in one place.
func notifyArgs(raw json.RawMessage, redact bool) ([]string, *channel.Error) {
	in, e := decode[notifyChange](raw)
	if e != nil {
		return nil, e
	}
	switch {
	case in.Clear && (in.URL != nil || in.Command != nil):
		return nil, bad("clear removes the whole channel and takes neither url nor command: send clear alone, or url, command, or both to set them")
	case in.Clear:
		return []string{"serve", "notify", "clear"}, nil
	case in.URL == nil && in.Command == nil:
		return nil, bad("give url, an http or https webhook such as https://ntfy.sh/<topic>, command, a shell command that reads the reminder's JSON on its standard input, or both; or clear true to remove the channel")
	}
	value := func(v string) string {
		if redact {
			return redactedValue
		}
		return v
	}
	args := []string{"serve", "notify", "set"}
	if in.URL != nil {
		target := strings.TrimSpace(*in.URL)
		if target == "" {
			return nil, bad("url is empty: give an http or https webhook, such as https://ntfy.sh/<topic>, or clear true to remove the channel")
		}
		if _, err := (config.Config{}).WithNotify(config.Notify{URL: target}); err != nil {
			return nil, bad("url is not an absolute http or https webhook with a host: give one such as https://ntfy.sh/<topic>")
		}
		args = append(args, "--url="+value(target))
	}
	if in.Command != nil {
		if strings.TrimSpace(*in.Command) == "" {
			return nil, bad("command is empty: give a shell command that reads the reminder's JSON on its standard input, or clear true to remove the channel")
		}
		if strings.ContainsRune(*in.Command, 0) {
			return nil, bad("command holds a NUL, which no shell command can")
		}
		args = append(args, "--command="+value(*in.Command))
	}
	return args, nil
}

// notifyEdit is settings.notify's build: notifyArgs with the values given.
func notifyEdit(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	args, e := notifyArgs(raw, false)
	return args, "", e
}

// sayNotify journals settings.notify as the command it ran with each value
// replaced by redactedValue: "flai serve notify set --url=<redacted>".
func sayNotify(raw json.RawMessage) string {
	args, e := notifyArgs(raw, true)
	if e != nil {
		return ""
	}
	return "flai " + strings.Join(args, " ")
}

// redactNotify is s with the URL and the command raw gives replaced by
// redactedValue, for a message that might repeat either: the longest first,
// so that a command holding the URL is replaced whole, and a value that is
// only white space not at all, since it is no secret and every space would
// go.
func redactNotify(raw json.RawMessage, s string) string {
	in, _ := decode[notifyChange](raw)
	var secrets []string
	for _, v := range []*string{in.URL, in.Command} {
		if v == nil || strings.TrimSpace(*v) == "" {
			continue
		}
		secrets = append(secrets, *v, strings.TrimSpace(*v))
	}
	slices.SortFunc(secrets, func(a, b string) int { return len(b) - len(a) })
	for _, secret := range secrets {
		s = strings.ReplaceAll(s, secret, redactedValue)
	}
	return s
}

// notifyAsked journals a settings.notify call: one that succeeded as
// sayNotify's line, and one that failed with its reason redacted by
// redactNotify, so that neither value reaches the journal or the run record.
func notifyAsked(raw json.RawMessage) func(any, *channel.Error) (string, string) {
	return func(_ any, err *channel.Error) (string, string) {
		if err != nil {
			return "failed", redactNotify(raw, err.Message)
		}
		return "done", sayNotify(raw)
	}
}

// notifyAnswer is settings.notify's method m answering the channel as
// ShowNotify shows it in place of flai's answer, which prints the URL and
// the command whole, and with a refusal's or a warning's words redacted by
// redactNotify.
func notifyAnswer(m channel.Method) channel.Method {
	return func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
		res, rerr := m(ctx, p, raw)
		if rerr != nil {
			out := *rerr
			out.Message = redactNotify(raw, out.Message)
			return res, &out
		}
		w, ok := res.(Written)
		if !ok {
			return res, nil
		}
		warnings := make([]string, 0, len(w.Warnings)+1)
		for _, s := range w.Warnings {
			warnings = append(warnings, redactNotify(raw, s))
		}
		var set config.Notify
		data := json.RawMessage("null")
		if json.Unmarshal(w.Data, &set) == nil {
			shown, err := json.Marshal(ShowNotify(set))
			if err != nil {
				return nil, failed(err)
			}
			data = shown
		} else {
			warnings = append(warnings, "flai's answer was not the channel it set, so it is left out; settings.get shows the channel")
		}
		return Written{Data: data, Warnings: warnings}, nil
	}
}
