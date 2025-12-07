package api

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"github.com/dastan-s01/devops-final/backend/models"
)

type Store struct {
	DB *sql.DB
}

func NewStore(dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	
	// Retry connection with exponential backoff
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		err = db.Ping()
		if err == nil {
			break
		}
		if i < maxRetries-1 {
			waitTime := time.Duration(i+1) * time.Second
			time.Sleep(waitTime)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database after %d attempts: %w", maxRetries, err)
	}
	
	s := &Store{DB: db}
	s.ensureTable()
	return s, nil
}

func (s *Store) ensureTable() error {
	_, err := s.DB.Exec(`CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		done BOOLEAN DEFAULT FALSE,
		created_at TIMESTAMP DEFAULT now()
	)`)
	return err
}

func (s *Store) CreateTodo(title string) (int64, error) {
	var id int64
	err := s.DB.QueryRow("INSERT INTO todos (title) VALUES ($1) RETURNING id", title).Scan(&id)
	return id, err
}

func (s *Store) ListTodos() ([]models.Todo, error) {
	rows, err := s.DB.Query("SELECT id, title, done, created_at FROM todos ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Todo
	for rows.Next() {
		var t models.Todo
		err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *Store) MarkDone(id int64) error {
	_, err := s.DB.Exec("UPDATE todos SET done = true WHERE id = $1", id)
	return err
}

// Worker helper: mark todos older than n days as done (example)
func (s *Store) MarkOldAsDone(days int) (int64, error) {
	res, err := s.DB.Exec("UPDATE todos SET done = true WHERE done = false AND created_at < $1", time.Now().AddDate(0, 0, -days))
	if err != nil {
		return 0, err
	}
	c, _ := res.RowsAffected()
	return c, nil
}