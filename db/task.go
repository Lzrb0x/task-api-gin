package db

import "context"

type Task struct{}

var TaskRepository = Task{}

type CreateTaskPayload struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (t *Task) CreateTask(payload CreateTaskPayload) (int, error) {
	var id int

	query := `INSERT INTO tasks (title, description, status) VALUES ($1, $2, $3) RETURNING id;`

	err := DB.QueryRow(context.Background(), query, payload.Title, payload.Description, payload.Status).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}
