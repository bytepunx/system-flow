package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/config"
)

// S-1041: the reminder channel is shown with no secret in it: the webhook's
// scheme and host alone, never its user, path, query, or fragment, and the
// command's program's base name alone, skipping the assignments before it.
func TestShowNotifyLeavesOutTheSecrets(t *testing.T) {
	for _, c := range []struct {
		name string
		in   config.Notify
		want NotifyShown
	}{
		{"none", config.Notify{}, NotifyShown{}},
		{"an ntfy topic", config.Notify{URL: "https://ntfy.sh/topic-s3cret"}, NotifyShown{URLSet: true, URLHost: "https://ntfy.sh"}},
		{"a user, a port, a query, and a fragment", config.Notify{URL: "http://me:pw@hooks.example.com:8443/t/abc?token=s3cret#x"},
			NotifyShown{URLSet: true, URLHost: "http://hooks.example.com:8443"}},
		{"white space around it", config.Notify{URL: " https://ntfy.sh/t "}, NotifyShown{URLSet: true, URLHost: "https://ntfy.sh"}},
		{"no scheme", config.Notify{URL: "ntfy.sh/t"}, NotifyShown{URLSet: true}},
		{"unparsable", config.Notify{URL: "https://ntfy.sh/%zz"}, NotifyShown{URLSet: true}},
		{"a program by its path", config.Notify{Command: "/usr/local/bin/notify-me --token s3cret"}, NotifyShown{CommandSet: true, CommandProgram: "notify-me"}},
		{"assignments first", config.Notify{Command: "TOKEN=s3cret  LEVEL=high curl -d @- https://ntfy.sh/t"}, NotifyShown{CommandSet: true, CommandProgram: "curl"}},
		{"assignments alone", config.Notify{Command: "TOKEN=s3cret"}, NotifyShown{CommandSet: true}},
		{"both", config.Notify{URL: "https://ntfy.sh/t", Command: "notify-send flai"},
			NotifyShown{URLSet: true, URLHost: "https://ntfy.sh", CommandSet: true, CommandProgram: "notify-send"}},
	} {
		if got := ShowNotify(c.in); got != c.want {
			t.Errorf("%s: ShowNotify(%+v) = %+v, want %+v", c.name, c.in, got, c.want)
		}
	}
	raw, err := json.Marshal(ShowNotify(config.Notify{URL: "https://ntfy.sh/t", Command: "curl"}))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"url_set":true,"url_host":"https://ntfy.sh","command_set":true,"command_program":"curl"}`; string(raw) != want {
		t.Errorf("shown as %s, want %s", raw, want)
	}
}

// S-1041: settings.notify sets the webhook, the shell command, or both, as
// flai serve notify set does, and clears the channel as flai serve notify
// clear does, under the settings action on for every project. Neither value
// reaches the journal, the run record, or the answer, which is the channel
// as ShowNotify shows it; flai's refusal is a rule with its reason, redacted.
func TestSettingsNotifySetsAndClearsTheChannel(t *testing.T) {
	p := withDocs(t)
	const target, command = "https://ntfy.sh/topic-s3cret", "TOKEN=abc123 curl -d @- https://ntfy.sh/topic-s3cret"
	var journal []Entry
	requests := inMemory()
	host := Host{Enabled: func(a, _ string) bool { return a == ActionSettings }, Record: func(e Entry) { journal = append(journal, e) }, Requests: requests}
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, host)["settings.notify"]
	call := func(params string, n int, ran Ran) (any, *channel.Error) {
		rec.ran = ran
		return m(context.Background(), p, json.RawMessage(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, params, n)))
	}
	answer := func(n config.Notify) Ran {
		out, err := json.Marshal(map[string]string{"url": n.URL, "command": n.Command})
		if err != nil {
			t.Fatal(err)
		}
		return Ran{Stdout: out}
	}
	quoted := func(s string) string { out, _ := json.Marshal(s); return string(out) }

	for i, c := range []struct {
		params string
		ran    Ran
		args   string
		shown  string
		detail string
	}{
		{`{"url":` + quoted(" "+target+" "), answer(config.Notify{URL: target}),
			"serve notify set --url=" + target + " --json",
			`{"url_set":true,"url_host":"https://ntfy.sh","command_set":false,"command_program":""}`,
			"flai serve notify set --url=<redacted>"},
		{`{"command":` + quoted(command), answer(config.Notify{URL: target, Command: command}),
			"serve notify set --command=" + command + " --json",
			`{"url_set":true,"url_host":"https://ntfy.sh","command_set":true,"command_program":"curl"}`,
			"flai serve notify set --command=<redacted>"},
		{`{"url":` + quoted(target) + `,"command":` + quoted(command), answer(config.Notify{URL: target, Command: command}),
			"serve notify set --url=" + target + " --command=" + command + " --json",
			`{"url_set":true,"url_host":"https://ntfy.sh","command_set":true,"command_program":"curl"}`,
			"flai serve notify set --url=<redacted> --command=<redacted>"},
		{`{"clear":true`, answer(config.Notify{}),
			"serve notify clear --json",
			`{"url_set":false,"url_host":"","command_set":false,"command_program":""}`,
			"flai serve notify clear"},
	} {
		res, e := call(c.params, 1+i, c.ran)
		if e != nil {
			t.Fatalf("%s: %+v", c.params, e)
		}
		if got := strings.Join(rec.runs[len(rec.runs)-1].Args, " "); got != c.args || rec.runs[len(rec.runs)-1].Dir != p.Root {
			t.Errorf("%s ran %q, want %q", c.params, got, c.args)
		}
		if w, ok := res.(Written); !ok || string(w.Data) != c.shown || w.Warnings == nil {
			t.Errorf("%s answered %#v, want %s", c.params, res, c.shown)
		}
		if got := journal[len(journal)-1]; got.Action != ActionSettings || got.Method != "settings.notify" || got.Outcome != "done" || got.Detail != c.detail {
			t.Errorf("%s journalled %+v, want %q", c.params, got, c.detail)
		}
		run, found, err := requests.runOf(runKey(p.Root, fmt.Sprintf("req-%08d", 1+i)))
		if err != nil || !found || run.Outcome != "done" || run.Detail != c.detail {
			t.Errorf("%s: the run record is %+v (found %v, %v), want its detail %q", c.params, run, found, err, c.detail)
		}
	}

	// flai's refusal is a rule with its reason, the values in it redacted
	why := "cannot save the channel " + target + " with " + command
	_, e := call(`{"url":`+quoted(target)+`,"command":`+quoted(command), 5, Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "msg": "command failed", "err": why}}})
	if want := "cannot save the channel <redacted> with <redacted>"; e == nil || e.Code != Rule || e.Message != want {
		t.Errorf("flai's refusal is a rule with its reason redacted: %+v, want %q", e, want)
	}
	if got := journal[len(journal)-1]; got.Outcome != "failed" || got.Detail != "cannot save the channel <redacted> with <redacted>" {
		t.Errorf("the failure journalled with its reason redacted: %+v", got)
	}
	// a warning flai logs is redacted too, and an answer that is not the channel is left out
	res, e := call(`{"url":`+quoted(target), 6, Ran{Stdout: []byte(`"not the channel"`), Events: []map[string]any{{"level": "WARN", "msg": "notify", "detail": "posting to " + target + " is slow"}}})
	if w, ok := res.(Written); e != nil || !ok || string(w.Data) != "null" || len(w.Warnings) != 2 || w.Warnings[0] != "posting to <redacted> is slow" ||
		!strings.Contains(w.Warnings[1], "left out") {
		t.Errorf("warnings redacted and the answer left out: %#v %+v", res, e)
	}

	n := len(rec.runs)
	for i, c := range []struct{ params, want string }{
		{`{"clear":false`, "give url"},
		{`{"clear":true,"url":"https://ntfy.sh/t"`, "clear removes the whole channel"},
		{`{"clear":true,"command":"notify-send"`, "clear removes the whole channel"},
		{`{"url":" "`, "url is empty"},
		{`{"command":"  "`, "command is empty"},
		{`{"url":"ftp://ntfy.sh/t"`, "not an absolute http or https webhook"},
		{`{"url":"ntfy.sh/s3cret"`, "not an absolute http or https webhook"},
		{`{"command":"a\u0000b"`, "holds a NUL"},
	} {
		_, e := call(c.params, 10+i, Ran{Stdout: []byte(`{}`)})
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, c.want) {
			t.Errorf("%s: %+v, want a refusal saying %q", c.params, e, c.want)
		}
		if e != nil && strings.Contains(e.Message, "s3cret") {
			t.Errorf("%s: the refusal repeats the value: %s", c.params, e.Message)
		}
	}
	if len(rec.runs) != n {
		t.Errorf("a refused call ran: %d commands", len(rec.runs)-n)
	}

	// refused while the settings action is off, or on for this project alone
	for i, h := range []Host{
		{Record: func(e Entry) { journal = append(journal, e) }},
		{Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root }, Record: func(e Entry) { journal = append(journal, e) }},
	} {
		_, e := writeMethods(rec.run, time.Now, h)["settings.notify"](context.Background(), p, json.RawMessage(fmt.Sprintf(`{"url":%s,"request_id":"req-%08d"}`, quoted(target), 30+i)))
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "flai serve enable settings") || len(rec.runs) != n {
			t.Errorf("host %d: refused and nothing runs: %+v, ran %d", i, e, len(rec.runs)-n)
		}
		if got := journal[len(journal)-1]; got.Outcome != "disabled" || got.Method != "settings.notify" {
			t.Errorf("host %d: the refusal journalled: %+v", i, got)
		}
	}

	all, err := json.Marshal(journal)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"topic-s3cret", "abc123", "ntfy.sh"} {
		if strings.Contains(string(all), secret) {
			t.Errorf("the journal holds %q: %s", secret, all)
		}
	}
}
