package database

import (
	"response-tracker-service/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

type TaskStore struct {
	db *sqlx.DB
}

func NewTaskStore(db *sqlx.DB) *TaskStore {
	return &TaskStore{db: db}
}

func (t *TaskStore) GetAll() ([]models.Task, error) {
	var tasks []models.Task

	query := `
	SELECT id, title, description, completed, created_at, updated_at 
	FROM tasks 
	ORDER BY created_at desc;
	`

	err := t.db.Select(&tasks, query)
	if err != nil {
		return nil, fmt.Errorf("ошибка метода GetAll: %w", err)
	}

	return tasks, nil
}

func (t *TaskStore) GetById(id int) (*models.Task, error) {
	var task models.Task

	query := `
	SELECT id, title, description, completed, created_at, updated_at 
	FROM tasks 
	WHERE id = $1
	ORDER BY created_at desc;
	`

	err := t.db.Get(&task, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("db.GetById: запись с таким id не найдена: %w", err)
		}
		return nil, fmt.Errorf("ошибка метода db.GetById: %w", err)
	}

	return &task, nil
}

func (t *TaskStore) Create(input *models.CreateTaskInput) (*models.Task, error) {
	var task models.Task

	query := `
    INSERT INTO tasks (title, description, completed, created_at, updated_at) 
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, title, description, completed, created_at, updated_at;
	`

	now := time.Now()

	err := t.db.QueryRowx(query, input.Title, input.Description, input.Completed, now, now).StructScan(&task)
	if err != nil {
		return nil, fmt.Errorf("ошибка метода db.Create: %w", err)
	}

	return &task, nil
}

func (t *TaskStore) Update(id int, input *models.UpdateTaskInput) (*models.Task, error) {

	task, err := t.GetById(id)
	if err != nil {
		return nil, fmt.Errorf("ошибка метода db.Update: %w", err)
	}

	if input.Title != nil {
		task.Title = *input.Title
	}

	if input.Description != nil {
		task.Description = *input.Description
	}

	if input.Completed != nil {
		task.Completed = *input.Completed
	}

	task.UpdatedAt = time.Now()

	query := `
    UPDATE tasks 
	SET title = $1, description = $2, completed = $3, updated_at = $4
	WHERE id = $5
	RETURNING id, title, description, completed, created_at, updated_at;
	`

	var updatedTask models.Task

	err = t.db.QueryRowx(query, task.Title, task.Description, task.Completed, task.UpdatedAt, id).StructScan(&updatedTask)
	if err != nil {
		return nil, fmt.Errorf("ошибка метода db.Update: %w", err)
	}

	return &updatedTask, nil
}

func (t *TaskStore) Delete(id int) error {

	query := `
    DELETE FROM tasks 
	WHERE id = $1;
	`

	result, err := t.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("ошибка метода db.Delete: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка метода db.Delete: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("ошибка метода db.Delete: запись с id не найдена: %w", err)
	}

	return nil
}
