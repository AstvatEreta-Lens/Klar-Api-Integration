package domain

type ClickUpTask struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ClickUpCommentRequest struct {
	Comment string `json:"comment" example:"This is a comment"`
}

type ClickUpAssignRequest struct {
	UserID int `json:"user_id" example:"12345"`
}

type ClickUpRepository interface {
	CreateTask(listID string, task ClickUpTask) (*ClickUpTask, error)
	UpdateTask(taskID string, task ClickUpTask) error
	GetTaskDetails(taskID string) (*ClickUpTask, error)
	AddComment(taskID string, comment string) error
	AssignTask(taskID string, userID int) error
}
