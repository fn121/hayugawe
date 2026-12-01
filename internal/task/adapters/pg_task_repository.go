package adapters

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fn121/hayugawe/internal/task/adapters/pg"
	"github.com/fn121/hayugawe/internal/task/app/query"
	"github.com/fn121/hayugawe/internal/task/domain/task"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type TaskPostgresRepository struct {
	queries pg.Queries
}


func (r *TaskPostgresRepository) AddTask(ctx context.Context, t task.Task) error {
	taskID, errConvert := stringToPgUUID(t.ID)
	if errConvert != nil {
		return errConvert
	}
	err := r.queries.CreateTask(ctx, 
		pg.CreateTaskParams{
			ID: taskID, 
			Title: t.Title,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to add task to repository: %w", err)
	}

	return nil
}

func (r *TaskPostgresRepository) UpdateTask(ctx context.Context, taskID string, tDomain task.Task) error {
	if err := tDomain.Validate(); err != nil {
		return err
	}
	
	tDBID, errConvert := stringToPgUUID(taskID)
	if errConvert != nil {
		return errConvert
	}
	taskDB, errTaskConvert := taskDomainToTaskDB(tDomain)
	if errTaskConvert!= nil {
		return fmt.Errorf("fail to convert task domain to task db, %w", errTaskConvert)
	}
	_, err := r.queries.UpdateTask(ctx, pg.UpdateTaskParams{ID: tDBID, Title: taskDB.Title, IsDone: taskDB.IsDone})

	if errors.Is(err, pgx.ErrNoRows) {
		return task.ErrTaskNotFound
	}

	return err
}

func (r *TaskPostgresRepository) FindTaskByID(ctx context.Context, taskID string) (*task.Task, error){
	tID, errConvert := stringToPgUUID(taskID)
	if errConvert != nil {
		return nil, errConvert
	}

	t, err := r.queries.FindTaskByID(ctx, tID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, task.ErrTaskNotFound
	}

	tDomain := taskDBToTaskDomain(t)
	return &tDomain, err
}

func (r *TaskPostgresRepository) FindTask(ctx context.Context) ([]task.Task, error){
	dbTasks, err := r.queries.FindTasks(ctx)
	if err != nil {
		return []task.Task{}, nil
	}

	tasks := taskListDBtoTaskListDomain(dbTasks)
	return tasks, nil
}

func (r *TaskPostgresRepository) GetTaskList(ctx context.Context) ([]query.Task, error){
	dbTasks, err := r.queries.FindTasks(ctx)
	if err != nil {
		return []query.Task{}, nil
	}

	tasks := taskListDBtoTaskListDomain(dbTasks)

	var queryTasks []query.Task

	for _, dt := range tasks {
		queryTasks = append(queryTasks, query.Task{ID: dt.ID, Title: dt.Title, IsDone: dt.IsDone })
	}
	return queryTasks, nil
}

func NewTaskPostgresRepository() (repo *TaskPostgresRepository, err error) {
	pool, err := NewPGXConnectionPool()
	if err != nil {
		return nil, fmt.Errorf("failed to open pgx pool conn: %w", err)
	}
	
	queries := pg.New(pool)

	return &TaskPostgresRepository{
		queries: *queries,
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

// run defer cleanup on main func to cleanup the connection
func NewPGXConnectionPool() (pool *pgxpool.Pool, err error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("require env DATABASE_URL")
	}

	pool, err = pgxpool.New(context.Background(), dsn)
	return
}

func stringToPgUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	err := u.Scan(s)

	if err != nil {
		return u, fmt.Errorf("%w: %w", task.ErrTaskInvalid, err )
	}

	return u, err
}

func boolToPgBool(b bool) pgtype.Bool {
	return pgtype.Bool{
		Bool:  b,
		Valid: true, // Wajib true agar tidak dianggap NULL di PostgreSQL
	}
}

func taskDBToTaskDomain(t pg.Task) task.Task {
	return task.Task{
		ID: t.ID.String(),
		Title: t.Title,
		IsDone: t.IsDone.Bool,
	}
}

func taskDomainToTaskDB(t task.Task) (pg.Task, error) {
	pgTaskUUID, err := stringToPgUUID(t.ID)
	if err != nil {
		return pg.Task{}, fmt.Errorf("invalid uuid, %w", err)
	}

	return pg.Task{
		ID: pgTaskUUID,
		Title: t.Title,
		IsDone: boolToPgBool(t.IsDone),
	}, nil
}

func taskListDBtoTaskListDomain(tlDB []pg.Task) []task.Task {
	var tasks []task.Task

	for _, t := range tlDB {
		tasks = append(tasks, taskDBToTaskDomain(t))
	}
	return tasks
}