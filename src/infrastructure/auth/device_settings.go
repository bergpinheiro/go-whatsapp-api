package auth

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func (r *Repository) GetSettingsRaw(ctx context.Context, deviceID string) ([]byte, bool, error) {
	if deviceID == "" {
		return nil, false, fmt.Errorf("device_id is required")
	}
	var raw sql.NullString
	err := r.db.QueryRowContext(ctx, r.q(`
		SELECT settings_json FROM device_settings WHERE device_id = ?
	`), deviceID).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !raw.Valid || raw.String == "" {
		return nil, false, nil
	}
	return []byte(raw.String), true, nil
}

func (r *Repository) UpsertSettingsRaw(ctx context.Context, deviceID string, rawJSON []byte) error {
	if deviceID == "" {
		return fmt.Errorf("device_id is required")
	}
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, r.q(`
		INSERT INTO device_settings (device_id, settings_json, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(device_id) DO UPDATE SET
			settings_json = excluded.settings_json,
			updated_at = excluded.updated_at
	`), deviceID, string(rawJSON), now)
	return err
}

func (r *Repository) DeleteSettings(ctx context.Context, deviceID string) error {
	if deviceID == "" {
		return fmt.Errorf("device_id is required")
	}
	_, err := r.db.ExecContext(ctx, r.q(`DELETE FROM device_settings WHERE device_id = ?`), deviceID)
	return err
}
