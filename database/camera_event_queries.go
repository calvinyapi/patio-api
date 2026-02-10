package database

import (
	"context"

	"github.com/calvinyapi/patio-api/models"
)

func CreateCameraEvent(event models.CameraEvent) error {
	query := `
	INSERT INTO camera_events (id, camera_id, label, confidence, priority, snapshot_url, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := Pool.Exec(context.Background(), query,
		event.ID,
		event.CameraID,
		event.Label,
		event.Confidence,
		event.Priority,
		event.SnapshotURL,
		event.CreatedAt,
	)

	return err
}
