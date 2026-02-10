package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func ConnectionDB() {
	//url := "postgres://calvinyapi:postgres@localhost:5432/postgres"
	url := "postgresql://postgres:Sephora2005@@db.pbgoufdkztdatthocnzw.supabase.co:5432/postgres"
	// On utilise "err" au lieu de "error"
	// On utilise "=" pour remplir la variable globale Pool
	var err error
	Pool, err = pgxpool.New(context.Background(), url)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Impossible de créer le pool: %v\n", err)
		os.Exit(1)
	}

	// --- LA VÉRIFICATION RÉELLE ---
	// On demande au Pool de tester la connexion
	err = Pool.Ping(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Impossible de joindre la base de données (Ping): %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Connexion établie et vérifiée avec succès !")
}
