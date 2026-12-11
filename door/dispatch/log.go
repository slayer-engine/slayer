package dispatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/slayer-engine/scrith/diskcache"
	"github.com/slayer-engine/scrith/slayerconfig"
)

// Where the log goes when the settings do not say: a folder of its own
// under the cache home, as every other keeper of files there does.
const (
	logFolder = "dispatch"
	logName   = "decisions.jsonl"
)

// The modes the log is made with.
const (
	logFolderMode = 0o755 // defined: a folder anyone may read
	logFileMode   = 0o644 // defined: a file anyone may read
)

// The two events a line of the log records.
const (
	eventDecision = "decision"
	eventOutcome  = "outcome"
)

// Entry is one line of the log: a decision, or the outcome reported for
// one. Wanted is the tier the score called for and Tier the one that
// answered. A decision line has no escalation and no outcome.
type Entry struct {
	Event      string   `json:"event"`
	Time       string   `json:"time"`
	Request    string   `json:"request"`
	Features   Features `json:"features"`
	Score      int      `json:"score"`
	Wanted     string   `json:"wanted"`
	Tier       string   `json:"tier"`
	Escalation string   `json:"escalation"`
	Outcome    string   `json:"outcome"`
}

// Log appends entries to a file, one JSON line each. It holds no file
// open between entries.
type Log struct {
	// Path is the file the lines are appended to.
	Path string
	// Now is the clock the lines are stamped with.
	Now func() time.Time
}

// LogPath is where the log goes: the file the settings name, which must
// be absolute, or else a file under the cache home found by lookup.
func LogPath(settings slayerconfig.Settings,
	lookup diskcache.Lookup) (string, error) {
	if named := settings.DispatchLog; named != "" {
		if !filepath.IsAbs(named) {
			return "", fmt.Errorf("dispatch: dispatch-log is %q, which "+
				"is not an absolute path", named)
		}
		return filepath.Clean(named), nil
	}
	home, err := diskcache.Home(lookup)
	if err != nil {
		return "", fmt.Errorf("dispatch: no dispatch-log setting, and "+
			"the cache home is not found: %w", err)
	}
	return filepath.Join(home, logFolder, logName), nil
}

// Append writes one entry as one line with one write, stamped with the
// time. A line already in the file is never changed.
func (log Log) Append(entry Entry) error {
	entry.Time = log.Now().UTC().Format(time.RFC3339Nano)
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	err = os.MkdirAll(filepath.Dir(log.Path), logFolderMode)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(log.Path,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY, logFileMode)
	if err != nil {
		return err
	}
	_, err = file.Write(append(line, '\n'))
	return errors.Join(err, file.Close())
}
