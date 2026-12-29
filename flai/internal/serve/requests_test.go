package serve

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
)

// S-0109: what one flai serve records of a detached write, the next reads.
func TestRequestsOutliveTheServeThatWroteThem(t *testing.T) {
	d := Dir(t.TempDir())
	at := time.Date(2026, 9, 24, 7, 0, 0, 0, time.UTC)
	res := &hostapi.Written{Data: json.RawMessage(`{"restarting":true}`), Warnings: []string{}}
	if err := d.Requests(func(all map[string]hostapi.Request) {
		all["k"] = hostapi.Request{Started: at, PID: 42, Until: at.Add(time.Hour), Done: true, Result: res}
	}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(d.requests())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("requests.json: %v %v", info, err)
	}
	var got hostapi.Request
	if err := d.Requests(func(all map[string]hostapi.Request) { got = all["k"] }); err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	if got.Result != nil {
		_ = json.Compact(&data, got.Result.Data)
	}
	if !got.Started.Equal(at) || got.PID != 42 || !got.Done || data.String() != `{"restarting":true}` {
		t.Errorf("read back %+v", got)
	}
}

// A file that is not the records is an error that names it, not a silent
// fresh start that would do repeats again.
func TestUnreadableRequestsSayWhichFile(t *testing.T) {
	d := Dir(t.TempDir())
	for _, content := range []string{"{", "null"} {
		if err := os.WriteFile(d.requests(), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		err := d.Requests(func(all map[string]hostapi.Request) { all["k"] = hostapi.Request{} })
		switch content {
		case "{":
			if err == nil || !strings.Contains(err.Error(), "requests.json") {
				t.Errorf("%q: %v", content, err)
			}
		default:
			if err != nil {
				t.Errorf("%q: %v", content, err)
			}
		}
	}
}

// S-1079: a process that gets no turn at the records says which lock it
// waited for, and neither reads nor changes them, so that the write is
// refused rather than run unrecorded.
func TestRequestsWithNoTurnChangeNothing(t *testing.T) {
	d := Dir(t.TempDir())
	if err := d.Requests(func(all map[string]hostapi.Request) { all["k"] = hostapi.Request{PID: 1} }); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(d.requests())
	if err != nil {
		t.Fatal(err)
	}
	lock := d.requests() + ".lock"
	unlock, err := filelock.Lock(lock, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	err = d.requestsWithin(30*time.Millisecond, func(all map[string]hostapi.Request) { called = true; clear(all) })
	if err == nil || !strings.Contains(err.Error(), lock) {
		t.Errorf("error does not name %s: %v", lock, err)
	}
	if called {
		t.Error("the records were changed without a turn")
	}
	if after, err := os.ReadFile(d.requests()); err != nil || !bytes.Equal(after, before) {
		t.Errorf("records changed: %s (%v)", after, err)
	}
	unlock()
	var got map[string]hostapi.Request
	if err := d.Requests(func(all map[string]hostapi.Request) { got = maps.Clone(all) }); err != nil || got["k"].PID != 1 {
		t.Errorf("once the lock is free: %v %v", got, err)
	}
}

// The first record makes the serve folder, which only the operator may read:
// the lock file, made before the records, must not make it first.
func TestRequestsMakeAFolderOnlyTheOperatorReads(t *testing.T) {
	d := Dir(filepath.Join(t.TempDir(), "flai", "serve"))
	if err := d.Requests(func(all map[string]hostapi.Request) { all["k"] = hostapi.Request{} }); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{string(d): 0o700, d.requests(): 0o600, d.requests() + ".lock": 0o600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Error(err)
		} else if info.Mode().Perm() != want {
			t.Errorf("%s has mode %o, want %o", path, info.Mode().Perm(), want)
		}
	}
}
