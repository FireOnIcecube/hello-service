package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"example.com/hello-service/domain"
	"example.com/hello-service/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	dbPool *pgxpool.Pool
}

var ErrTaskNotFound = errors.New("task not found")

func NewTaskRepository(
	dbPool *pgxpool.Pool,
) *TaskRepository {
	return &TaskRepository{
		dbPool: dbPool,
	}
}

func (r *TaskRepository) GetAll(
	ctx context.Context,
) ([]models.Task, error) {

	rows, err := r.dbPool.Query(
		ctx,
		`SELECT id,title,completed 
		FROM tasks 
		ORDER BY id;`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tasks := make([]models.Task, 0)
	for rows.Next() {
		var task models.Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Completed,
		)

		if err != nil {

			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {

		return nil, err
	}

	return tasks, nil

}

func (r *TaskRepository) Create(
	ctx context.Context,
	title string,
) (models.Task, error) {

	var task models.Task

	err := r.dbPool.QueryRow(
		ctx,
		`
		INSERT INTO tasks (title)
		VALUES ($1)
		RETURNING id , title , completed
		`,
		title,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Completed,
	)

	if err != nil {
		return models.Task{}, err
	}

	return task, nil

}

func (r *TaskRepository) Update(ctx context.Context,
	id int, title string, completed bool) (models.Task, error) {

	var task models.Task

	err := r.dbPool.QueryRow(
		ctx,
		`
		UPDATE tasks
		SET
			title = $1,
			completed = $2
		WHERE id = $3
		RETURNING id, title, completed;
		`,
		title,
		completed,
		id,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Completed,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.Task{}, ErrTaskNotFound
	}

	if err != nil {
		return models.Task{}, err
	}

	return task, nil
}

func (r *TaskRepository) Delete(ctx context.Context,
	id int) error {

	var deletedTaskID int

	err := r.dbPool.QueryRow(
		ctx,
		`
			DELETE FROM tasks
			WHERE id = $1
			RETURNING id;
			`,
		id,
	).Scan(
		&deletedTaskID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTaskNotFound
		}

		return err
	}

	return nil

}

func (r *TaskRepository) Patch(ctx context.Context,
	id int, title *string, completed *bool) (models.Task, error) {

	var task models.Task

	setClauses := make([]string, 0, 10)
	args := make([]any, 0, 10)

	// 使用的 sql 語法
	var sqlStr string

	if title != nil {

		args = append(args, *title)
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", len(args)))
	}

	if completed != nil {
		args = append(args, *completed)
		setClauses = append(setClauses, fmt.Sprintf("completed = $%d", len(args)))

	}

	args = append(args, id)

	// 沒有進行查詢則改為 select
	if len(setClauses) > 0 {
		setClausesStr := strings.Join(setClauses, ", ")

		sqlStr = fmt.Sprintf(
			"UPDATE tasks SET %s WHERE id = $%d RETURNING id, title, completed",
			setClausesStr, len(args))
	} else {
		sqlStr = fmt.Sprintf(
			"SELECT id, title, completed FROM tasks WHERE id = $%d", len(args),
		)
	}

	err := r.dbPool.QueryRow(
		ctx,
		sqlStr,
		args...,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Completed,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.Task{}, domain.ErrTaskNotFound
	}

	if err != nil {
		return models.Task{}, err
	}

	return task, nil

}
