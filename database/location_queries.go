package database

import (
	"context"

	"github.com/google/uuid"
)

func CreateLocation(ctx context.Context, userID uuid.UUID, name string, address string) string {
	var newID uuid.UUID

	// On utilise RETURNING id pour récupérer l'UUID généré par Supabase
	query := `
        INSERT INTO locations (user_id, name, address) 
        VALUES ($1, $2, $3)`

	err := Pool.QueryRow(ctx, query, userID, name, address).Scan(&newID)

	if err != nil {
		return ""
	}

	return "Location created with ID: " + newID.String()
}
