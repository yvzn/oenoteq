package db

import (
	"context"
	"fmt"
)

// ExportTo writes a consistent, standalone copy of the database to path: one
// SQLite file with no -wal/-shm side files, safe to take while the app is
// writing. VACUUM INTO refuses an existing non-empty file, so path must be
// fresh. Needs SQLite 3.27+.
func (d *DB) ExportTo(ctx context.Context, path string) error {
	if _, err := d.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		return fmt.Errorf("exporting database: %w", err)
	}
	return nil
}
