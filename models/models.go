package models

import (
	"time"

	"github.com/google/uuid"
)

// User : Le propriétaire du système
type User struct {
	ID           uuid.UUID `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // "-" cache le mot de passe dans les exports JSON
	CreatedAt    time.Time `json:"created_at"`
	// Liste des emplacements (chargée via une jointure)
	Locations []Location `json:"locations,omitempty"`
}

// Location : Une boutique ou un entrepôt
type Location struct {
	ID            uuid.UUID              `json:"id"`
	UserID        uuid.UUID              `json:"user_id"`
	Name          string                 `json:"name"`
	Timezone      string                 `json:"timezone"`
	BusinessHours map[string]interface{} `json:"business_hours"` // Utilisation de map pour le JSONB
	CreatedAt     time.Time              `json:"created_at"`
}

// Camera : L'unité de captation
type Camera struct {
	ID         uuid.UUID `json:"id"`
	LocationID uuid.UUID `json:"location_id"`
	Name       string    `json:"name"`
	RTSPUrl    string    `json:"rtsp_url"`
	IsActive   bool      `json:"is_active"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	// Liste des fonctionnalités activées (chargées via une jointure)
	ActiveFeatures []Feature `json:"active_features,omitempty"`
}

// CameraEvent : Une détection faite par l'Engine
type CameraEvent struct {
	ID          uuid.UUID `json:"id"`
	CameraID    uuid.UUID `json:"camera_id"`
	Label       string    `json:"label"`
	Confidence  float64   `json:"confidence"`
	Priority    int       `json:"priority"`
	SnapshotURL string    `json:"snapshot_url"`
	CreatedAt   time.Time `json:"created_at"`
}

type Feature struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"` // ex: "person_detection"
	Description string    `json:"description"`
}
