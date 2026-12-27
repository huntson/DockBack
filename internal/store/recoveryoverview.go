package store

import "context"

// WalkRecoveryHistory streams compact rows, fetching a manifest only for
// the newest successful archive of each target. Do not call back into the
// database from visit, which runs with the cursor open.
func (s *Store) WalkRecoveryHistory(ctx context.Context, visit func(*Backup, *Drill)) error {
	rows, err := s.db.QueryContext(ctx, `WITH ranked AS (
 SELECT id,row_number() OVER (PARTITION BY node_id,target_name,status ORDER BY created_at DESC,id DESC) AS n
 FROM backups WHERE status IN ('success','failed'))
 SELECT b.id,b.node_id,b.target_name,b.stack,b.status,b.verified,b.size_bytes,coalesce(b.locations,''),
 CASE WHEN r.n=1 AND b.status='success' THEN coalesce(b.manifest_json,'') ELSE '' END,
 coalesce(d.ran_at,0),coalesce(d.ok,0)
 FROM ranked r JOIN backups b ON r.id=b.id LEFT JOIN restore_drills d ON d.backup_id=b.id
 WHERE b.status='success' OR r.n=1 ORDER BY b.created_at DESC,b.id DESC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var b Backup
		var d Drill
		if err := rows.Scan(&b.ID, &b.NodeID, &b.TargetName, &b.Stack, &b.Status, &b.Verified, &b.SizeBytes, &b.LocationsJSON, &b.ManifestJSON, &d.RanAt, &d.OK); err != nil {
			return err
		}
		d.BackupID = b.ID
		visit(&b, &d)
	}
	return rows.Err()
}
