package postgres

import (
	"context"
	"database/sql"
	"time"
)

// fenceAlignmentsTx cancels the queued or running alignment jobs that
// where selects, so a lease claimed before an access change cannot
// publish afterwards. Completed maps are left alone.
func fenceAlignmentsTx(ctx context.Context, tx *sql.Tx, where string, args ...any) error {
	_, err := tx.ExecContext(ctx, q(`UPDATE alignment_jobs SET state='cancelled',lease='',updated=?
 WHERE state IN ('queued','running') AND `+where), append([]any{time.Now().UnixMilli()}, args...)...)
	return err
}
