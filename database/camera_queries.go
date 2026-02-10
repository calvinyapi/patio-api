package database

import (
	"context"
	"fmt"

	"github.com/calvinyapi/patio-api/models"
)

var ctx = context.Background()

func CreateCamera(locationID string, name string, rtspUrl string, isActive bool, status string) (models.Camera, error) {
	cam := models.Camera{}

	query := `
		INSERT INTO cameras (location_id, name, rtsp_url, is_active, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, location_id, name, rtsp_url, is_active, status, created_at
	`
	if locationID == "" || name == "" || rtspUrl == "" || status == "" {
		return cam, fmt.Errorf("All fields are required")
	}

	err := Pool.QueryRow(ctx, query, locationID, name, rtspUrl, isActive, status).Scan(
		&cam.ID,
		&cam.LocationID,
		&cam.Name,
		&cam.RTSPUrl,
		&cam.IsActive,
		&cam.Status,
		&cam.CreatedAt,
	)

	if err != nil {
		return cam, err
	}

	return cam, nil
}

func GetCamerasByLocationID(locationID string) ([]models.Camera, error) {
	cameras := []models.Camera{}

	query := "SELECT id, location_id, name, rtsp_url, is_active, status FROM camera WHERE location_id=$1"

	rows, err := Pool.Query(ctx, query, locationID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var cam models.Camera

		err := rows.Scan(
			&cam.ID,
			&cam.LocationID,
			&cam.Name,
			&cam.RTSPUrl,
			&cam.IsActive,
			&cam.Status,
		)
		if err != nil {
			return nil, err
		}

		cameras = append(cameras, cam)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return cameras, nil
}

func GetCameraEventsByCameraID(cameraID string) ([]models.CameraEvent, error) {
	events := []models.CameraEvent{}

	query := "SELECT id, camera_id, label, confidence, priority, snapshot_url, created_at FROM camera_events WHERE camera_id=$1"

	rows, err := Pool.Query(ctx, query, cameraID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var event models.CameraEvent

		err := rows.Scan(
			&event.ID,
			&event.CameraID,
			&event.Label,
			&event.Confidence,
			&event.Priority,
			&event.SnapshotURL,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func GetCameraInfosById(cameraID string) (models.Camera, error) {
	var cam models.Camera

	query := "SELECT id, location_id, name, rtsp_url, is_active, status, created_at FROM camera WHERE id=$1"

	err := Pool.QueryRow(ctx, query, cameraID).Scan(
		&cam.ID,
		&cam.LocationID,
		&cam.Name,
		&cam.RTSPUrl,
		&cam.IsActive,
		&cam.Status,
		&cam.CreatedAt,
	)

	if err != nil {
		return cam, err
	}

	return cam, nil
}

func DeleteCameraByID(cameraID string) error {
	query := "DELETE FROM camera WHERE id=$1"

	_, err := Pool.Exec(ctx, query, cameraID)
	if err != nil {
		return err
	}

	return nil
}

func CountEventsByCameraID(cameraID string) (int, error) {
	var count int

	query := "SELECT COUNT(*) FROM camera_events WHERE camera_id=$1"

	err := Pool.QueryRow(ctx, query, cameraID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func CountEventsByuserID(userID string) (int, error) {
	var count int

	query := `
		SELECT COUNT(ce.*)
		FROM camera_events ce
		JOIN camera c ON ce.camera_id = c.id
		JOIN location l ON c.location_id = l.id
		WHERE l.user_id = $1
	`

	err := Pool.QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
