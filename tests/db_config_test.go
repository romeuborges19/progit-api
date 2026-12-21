package tests

import (
	"testing"

	"main/internal/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDatabaseConfigKeepsSpecialCharactersLiteral(t *testing.T) {
	config := db.Config{
		Host:     "db.internal",
		Port:     "6543",
		User:     "app user",
		Password: "p@ss w:rd/?#&= sslmode=disable",
		Name:     "progit",
		SSLMode:  "require",
	}
	parsed, err := pgxpool.ParseConfig(config.URL())
	if err != nil {
		t.Fatal(err)
	}
	conn := parsed.ConnConfig
	if conn.Host != config.Host || conn.Port != 6543 || conn.User != config.User ||
		conn.Password != config.Password || conn.Database != config.Name || conn.TLSConfig == nil {
		t.Fatalf("parsed = host %q port %d user %q password %q database %q tls %v",
			conn.Host, conn.Port, conn.User, conn.Password, conn.Database, conn.TLSConfig != nil)
	}
}
