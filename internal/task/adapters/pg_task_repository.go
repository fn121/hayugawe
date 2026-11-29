package adapters

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fn121/hayugawe/internal/task/domain/task"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type TaskPostgresRepository struct {
	db *sql.DB
}


func (r *TaskPostgresRepository) AddTask(ctx context.Context, task task.Task) error {
	return errors.New("not implemented")
}
func (r *TaskPostgresRepository) UpdateTask(ctx context.Context, taskID string, task task.Task) error {
	return errors.New("not implemented")
}
func (r *TaskPostgresRepository) FindTaskByID(ctx context.Context, taskID string) (*task.Task, error){
	return nil, errors.New("not implemented")
}
func (r *TaskPostgresRepository) FindTask(ctx context.Context) ([]task.Task, error){
	return nil, errors.New("not implemented")
}

func NewTaskPostgresRepository() (*TaskPostgresRepository, error) {
	db, err := NewPostgreSQLConnection()
	if err != nil {
		return nil, fmt.Errorf("fail to create new task repo: %w", err)
	}

	return &TaskPostgresRepository{
		db: db,
	}, nil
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
