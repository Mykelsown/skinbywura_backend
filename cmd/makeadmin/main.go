// Command makeadmin gives an existing account access to the owner dashboard (/admin).
//
// The owner signs up on the site first, then runs once:
//
//	go run ./cmd/makeadmin -email owner@example.com
//
// Inside the Render container: /app/makeadmin -email owner@example.com. Add -revoke to remove access.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Mykelsown/skinbywura_backend.git/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	email := flag.String("email", "", "email of an account that already exists")
	revoke := flag.Bool("revoke", false, "remove owner access instead of granting it")
	flag.Parse()
	_ = godotenv.Load()

	addr := strings.TrimSpace(strings.ToLower(*email))
	if addr == "" {
		log.Fatal("usage: makeadmin -email owner@example.com [-revoke]")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := store.Connection(dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer db.Pool.Close()

	if err := db.SetAdmin(context.Background(), addr, !*revoke); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Fatalf("no account with email %s: sign up on the site first", addr)
		}
		log.Fatalf("update: %v", err)
	}
	if *revoke {
		fmt.Printf("%s no longer has owner access\n", addr)
	} else {
		fmt.Printf("%s now has owner access. Sign in and open /admin\n", addr)
	}
}
