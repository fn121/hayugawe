package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// run defer cleanup on main func to cleanup the connection
func NewPGXConnectionPool() (pool *pgxpool.Pool, err error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("require env DATABASE_URL")
	}

	pool, err = pgxpool.New(context.Background(), dsn)
	return
}


func NewPostgreSQLConnection() (*sql.DB, error) {
	// Format DSN (Data Source Name)
	// example: "postgres://user:password@localhost:5432/nama_db?sslmode=disable"
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("require env DATABASE_URL")
	}

	// Membuka koneksi menggunakan driver "pgx"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Fail to configure database: %v\n", err)
	}
	defer db.Close()

	// Pengaturan connection pool standar (opsional tapi disarankan)
	db.SetMaxOpenConns(25)                 // Maksimal koneksi terbuka
	db.SetMaxIdleConns(25)                 // Maksimal koneksi idle di pool
	db.SetConnMaxLifetime(5 * time.Minute) // Masa aktif maksimal tiap koneksi

	// Verifikasi koneksi ke database dengan timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Fail to connect to PostgreSQL: %v\n", err)
	}

	fmt.Println("success connect to PostgreSQL!")

	return db, nil
}
