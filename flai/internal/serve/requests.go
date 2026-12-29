package serve

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
)

// The records of detached host writes (S-0109) lie beside flai serve's
// state, so that a write that ends the flai serve taking it (a restart of
// serve, an upgrade) is still known to the next one when the dashboard asks
// again.

func (d Dir) requests() string { return filepath.Join(string(d), "requests.json") }

var requestsMu sync.Mutex

// requestsWait is how long Requests waits for its turn at the records while
// other processes have theirs, well within the minute a dashboard waits for
// a write.
const requestsWait = 10 * time.Second

// Requests changes the records of the writes run, read from the file and
// written back whole. flai serve and every flai hostapi write them, so
// processes take turns by a lock file from the read to the write (I-0539).
// When no turn comes in requestsWait it is an error, and change is not
// called: a record lost could have a write done twice, so its callers refuse
// a write they cannot record.
func (d Dir) Requests(change func(map[string]hostapi.Request)) error {
	return d.requestsWithin(requestsWait, change)
}

func (d Dir) requestsWithin(wait time.Duration, change func(map[string]hostapi.Request)) error {
	requestsMu.Lock()
	defer requestsMu.Unlock()
	// made here, for the lock would make it readable by others
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return err
	}
	unlock, err := filelock.Lock(d.requests()+".lock", wait)
	if err != nil {
		return fmt.Errorf("take a turn at the records of writes: %w", err)
	}
	defer unlock()
	all := map[string]hostapi.Request{}
	data, err := os.ReadFile(d.requests())
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(data, &all); err != nil {
			return fmt.Errorf("%s is not the records flai serve wrote (%w); remove it, and repeats of requests made before are done again", d.requests(), err)
		}
		if all == nil {
			all = map[string]hostapi.Request{}
		}
	}
	change(all)
	return d.write(d.requests(), all)
}
