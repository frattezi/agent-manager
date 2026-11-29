package rebuild

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// KeptLogs is how many build logs stay on disk.
const KeptLogs = 5

// LogsDir is where a Rebuild started from the manager keeps its logs.
func LogsDir(configDir string) string { return filepath.Join(configDir, "rebuild-logs") }

// CreateLog opens a new timestamped log in dir and prunes the oldest ones so
// KeptLogs remain, the new one included. The names sort by time.
func CreateLog(dir string, now time.Time) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("rebuild-%s.log", now.UTC().Format("20060102-150405.000"))
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, err
	}
	logs, err := filepath.Glob(filepath.Join(dir, "rebuild-*.log"))
	if err != nil {
		return f, err
	}
	sort.Strings(logs)
	for len(logs) > KeptLogs {
		os.Remove(logs[0])
		logs = logs[1:]
	}
	return f, nil
}
