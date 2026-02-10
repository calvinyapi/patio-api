package database

import (
	"context"
	"fmt"

	"github.com/calvinyapi/patio-api/models"
)

func GetUserInformationsByMail(mail string) (models.User, error) {
	u := models.User{}

	query := "SELECT id, username, email, password_hash, created_at FROM users WHERE email=$1"

	// On liste chaque champ avec un & devant
	// L'ordre doit être identique au SELECT : id, username, email, password_hash, created_at
	err := Pool.QueryRow(context.Background(), query, mail).Scan(
		&u.ID,
		&u.Username,
		&u.Email,
		&u.PasswordHash,
		&u.CreatedAt,
	)

	if err != nil {
		return u, fmt.Errorf("utilisateur introuvable: %w", err)
	}

	// 2. Récupérer ses locations
	// On utilise l'ID récupéré juste au-dessus, c'est plus sûr que le mail
	locations, err := GetUserLocationsByMail(mail)
	if err != nil {
		fmt.Println("Info: Aucune location trouvée pour cet utilisateur")
	}
	fmt.Printf("User %s has %d locations\n", u.Email, len(locations))
	fmt.Printf("%s", mail)
	u.Locations = locations
	return u, nil
}

func GetUserLocationsByMail(mail string) ([]models.Location, error) {
	// 1. On prépare la slice (la liste) vide
	locations := []models.Location{}

	query := "SELECT id, user_id, name, timezone, business_hours FROM locations WHERE user_id=(SELECT id FROM users WHERE email=$1)"

	// 2. On utilise Query (pour plusieurs lignes)
	rows, err := Pool.Query(context.Background(), query, mail)
	if err != nil {
		return nil, err
	}

	// IMPORTANT : On libère la connexion à la fin de la fonction
	defer rows.Close()

	// 3. On boucle sur chaque ligne trouvée
	for rows.Next() {
		var loc models.Location

		// On scanne la ligne actuelle dans une variable temporaire 'loc'
		err := rows.Scan(
			&loc.ID,
			&loc.UserID,
			&loc.Name,
			&loc.Timezone,
			&loc.BusinessHours,
		)
		if err != nil {
			return nil, err
		}

		// On ajoute la location à notre liste
		locations = append(locations, loc)
	}

	// 4. On vérifie s'il y a eu une erreur pendant la lecture des lignes
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return locations, nil
}

func GetOwnerByCameraID(cameraID string) (models.User, error) {
	user := models.User{}

	query := `
	SELECT u.id, u.username, u.email, u.password_hash
	FROM users u
	JOIN location l ON u.id = l.user_id
	JOIN camera c ON l.id = c.location_id
	WHERE c.id = $1
	`

	if cameraID == "" {
		return user, fmt.Errorf("Camera ID is required")
	}

	err := Pool.QueryRow(context.Background(), query, cameraID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil {
		return user, err
	}

	return user, nil
}

func CreateUser(username, email, passwordHash string) (models.User, error) {

	var user models.User

	query := `
	INSERT INTO users (username, email, password_hash)
	VALUES ($1, $2, $3)
	RETURNING id, username, email, password_hash
	`

	if username == "" || email == "" || passwordHash == "" {
		return user, fmt.Errorf("All fields are required")
	}

	err := Pool.QueryRow(context.Background(), query, username, email, passwordHash).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil {
		return user, err
	}

	return user, nil

}

func LoginUser(email, passwordHash string) (models.User, error) {
	var user models.User

	query := `
	SELECT id, username, email, password_hash, created_at
	FROM users
	WHERE email = $1 AND password_hash = $2
	`
	if email == "" || passwordHash == "" {
		return user, fmt.Errorf("Email and password are required")
	}

	err := Pool.QueryRow(context.Background(), query, email, passwordHash).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	locations, err := GetUserLocationsByMail(email)

	if err != nil {
		fmt.Println("Info: Aucune location trouvée pour cet utilisateur")
	}

	user.Locations = locations

	if err != nil {
		return user, fmt.Errorf("Invalid email or password: %w", err)
	}

	fmt.Printf("User %s logged in with %d locations\n", user.Email, len(locations))
	return user, nil
}
