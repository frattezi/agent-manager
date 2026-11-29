// Package read finds and reads Fractory's Ticket Snapshots on disk.
package read

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/YoanWai/agent-manager/internal/fractoryhome"
	"github.com/YoanWai/agent-manager/internal/ui/tickets"
)

// Dir is `$FRACTORY_HOME/tickets`, empty when the home does not resolve.
func Dir() string { return fractoryhome.Sub("tickets") }

// Load reads every .json document in dir, whatever its name. A document that
// does not parse is skipped and named in skipped with its reason; a directory
// that cannot be read yields one reason and no snapshots. A missing directory
// is not a failure: the factory has simply written nothing.
func Load(dir string) (snapshots []tickets.Snapshot, skipped []error) {
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, []error{err}
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			skipped = append(skipped, fmt.Errorf("%s: %w", entry.Name(), err))
			continue
		}
		s, err := tickets.Parse(data)
		if err != nil {
			skipped = append(skipped, fmt.Errorf("%s: %w", entry.Name(), err))
			continue
		}
		snapshots = append(snapshots, s)
	}
	return snapshots, skipped
}
