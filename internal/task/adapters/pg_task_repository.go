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
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type TaskPostgresRepository struct {
	queries pg.Queries
}


func (r *TaskPostgresRepository) AddTask(ctx context.Context, t task.Task) error {

	tModel, modelErr := toModel(t)
	if modelErr != nil {
		return fmt.Errorf("failed to add task to repository: %w", modelErr)
	}
	
	err := r.queries.CreateTask(ctx, pg.CreateTaskParams{
		ID: tModel.ID,
		Title: tModel.Title,
		IsDone: tModel.IsDone,
		UserID: tModel.UserID,
		CreatedAt: tModel.CreatedAt,
		UpdatedAt: tModel.UpdatedAt,
	})

	if err != nil {
		return fmt.Errorf("failed to add task to repository: %w", err)
	}

	return nil
}

func (r *TaskPostgresRepository) UpdateTask(ctx context.Context, taskID string, tDomain task.Task, userID task.UserID) error {
	if err := tDomain.Validate(); err != nil {
		return err
	}

	// check access
	if errAccessTask := task.CanUserSeeTask(userID, tDomain); errAccessTask != nil {
		return fmt.Errorf("failed to udpate task: %w", errAccessTask)
	}
	

	tModel, errTaskConvert := toModel(tDomain)
	if errTaskConvert!= nil {
		return fmt.Errorf("fail to convert task domain to task db, %w", errTaskConvert)
	}
	_, err := r.queries.UpdateTask(ctx, pg.UpdateTaskParams{
		ID: tModel.ID, 
		Title: tModel.Title, 
		IsDone: tModel.IsDone,
		UpdatedAt: tModel.UpdatedAt,
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return task.ErrTaskNotFound
	}

	return err
}

func (r *TaskPostgresRepository) FindTaskByID(ctx context.Context, taskID string, userID task.UserID) (*task.Task, error){
	tID, errConvert := stringToPgUUID(taskID)
	if errConvert != nil {
		return nil, errConvert
	}

	t, err := r.queries.FindTaskByID(ctx, tID)

	if err != nil { 
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, task.ErrTaskNotFound
		}
		return nil, fmt.Errorf("failed to find task by id: %w", err) 
	}

	tDomain, err := toDomain(t)
	if err != nil {
		return nil, fmt.Errorf("failed to find task by id: %w", err)
	}

	// check access
	if errAccessTask := task.CanUserSeeTask(userID, *tDomain); errAccessTask != nil {
		return nil, fmt.Errorf("failed to find task by id: %w", errAccessTask)
	}

	return tDomain, err
}

func (r *TaskPostgresRepository) FindTask(ctx context.Context, userID task.UserID) ([]task.Task, error){
	dbTasks, err := r.findTasksByUserID(ctx, userID)

	if err != nil {
		return []task.Task{}, fmt.Errorf("failed to find tasks: %w", err)
	}

	tasks, err := taskListDBtoTaskListDomain(dbTasks)
	if err != nil {
		return []task.Task{}, fmt.Errorf("failed to find tasks: %w", err)
	}
	return tasks, nil
}

func (r *TaskPostgresRepository) GetTaskList(ctx context.Context, userID task.UserID) ([]query.Task, error){
	dbTasks, err := r.findTasksByUserID(ctx, userID)

	if err != nil {
		log.Print(fmt.Errorf("failed to get tasklist: %w", err))
		return []query.Task{}, fmt.Errorf("failed to get tasklist: %w", err)
	}

	tasks, err := taskListDBtoTaskListDomain(dbTasks)
	if err != nil {
		log.Print(fmt.Errorf("failed to get tasklist: %w", err))
		return []query.Task{}, fmt.Errorf("failed to get tasklist: %w", err)
	}

	var queryTasks []query.Task

	for _, dt := range tasks {
		queryTasks = append(queryTasks, query.Task{ID: dt.ID(), Title: dt.Title(), IsDone: dt.IsDone() })
	}
	return queryTasks, nil
}

// adapters/task_postgres_repository.go
func (r *TaskPostgresRepository) DeleteTask(ctx context.Context, taskID string, userID task.UserID) error {
	tDomain, err := r.FindTaskByID(ctx, taskID, userID)
	if err != nil {
		return  fmt.Errorf("failted to delete task: %w", err)
	}
	// check access
	if errAccessTask := task.CanUserSeeTask(userID, *tDomain); errAccessTask != nil {
		return fmt.Errorf("failed to udpate task: %w", errAccessTask)
	}

	rowsAffected, err := r.queries.DeleteTask(ctx, pg.DeleteTaskParams {
		ID: pgTypeUUIDParse(taskID),
		UserID: pgTypeUUIDParse(string(userID)),
	})

	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	if rowsAffected == 0 {
		return task.ErrTaskNotFound
	}

	return nil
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

func toDomain(t pg.Task) (*task.Task, error) {
	ta, err := task.BuildTask(
		t.ID.String(), 
		task.UserID(t.UserID.String()), 
		t.Title, 
		t.IsDone.Bool,
		t.CreatedAt.Time,
		t.UpdatedAt.Time,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to convert task db to domain: %w", err)
	}
	return ta, err
}

func toModel(t task.Task) (pg.Task, error) {
	pgTaskUUID, err := stringToPgUUID(t.ID())
	if err != nil {
		return pg.Task{}, fmt.Errorf("invalid uuid, %w", err)
	}

	return pg.Task{
		ID: pgTaskUUID,
		Title: t.Title(),
		IsDone: boolToPgBool(t.IsDone()),
		UserID: pgtype.UUID{
			Bytes: uuid.MustParse(string(t.UserID())),
			Valid: true,
		},
		CreatedAt: pgtype.Timestamptz{
			Time: t.CreatedAt().UTC(),
			Valid: true,
		},
		UpdatedAt: pgtype.Timestamptz{
			Time: t.UpdatedAt().UTC(),
			Valid: true,
		},
	}, nil
}

func taskListDBtoTaskListDomain(tlDB []pg.Task) ([]task.Task, error) {
	var tasks []task.Task

	for _, t := range tlDB {
		nt, err := toDomain(t)
		if err != nil {
			return []task.Task{}, fmt.Errorf("failed to convert tasklist db to tasklist domain: %w", err)
		}
		tasks = append(tasks, *nt)
	}
	return tasks, nil
}

func (r *TaskPostgresRepository) findTasksByUserID(ctx context.Context, userID task.UserID)([]pg.Task, error){
	return r.queries.FindTasks(ctx, pgtype.UUID{
		Bytes: uuid.MustParse(string(userID)),
		Valid: true,
	})
}

func pgTypeUUIDParse(s string) pgtype.UUID {
	return pgtype.UUID{
			Bytes: uuid.MustParse(string(s)),
			Valid: true,
		}
}