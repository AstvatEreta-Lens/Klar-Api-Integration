package clickup_api

import (
	"klar-api/internal/domain"
	"klar-api/pkg/logger"
)

type clickUpClient struct {
	logger  *logger.Logger
	baseURL string
}

func NewClickUpClient(logger *logger.Logger, baseURL string) domain.ClickUpRepository {
	return &clickUpClient{
		logger:  logger,
		baseURL: baseURL,
	}
}

func (c *clickUpClient) CreateTask(listID string, task domain.ClickUpTask) (*domain.ClickUpTask, error) {
	c.logger.Info("Creating task in list %s: %s", listID, task.Name)

	// Sample data logic
	task.ID = "task-123"

	c.logger.Info("Successfully created task %s", task.ID)
	return &task, nil
}

func (c *clickUpClient) UpdateTask(taskID string, task domain.ClickUpTask) error {
	c.logger.Info("Updating task %s", taskID)

	c.logger.Info("Successfully updated task %s", taskID)
	return nil
}

func (c *clickUpClient) GetTaskDetails(taskID string) (*domain.ClickUpTask, error) {
	c.logger.Info("Fetching details for task %s", taskID)

	task := &domain.ClickUpTask{
		ID:          taskID,
		Name:        "Sample Task",
		Description: "This is a sample task description",
	}

	c.logger.Info("Successfully fetched details for task %s", taskID)
	return task, nil
}

func (c *clickUpClient) AddComment(taskID string, comment string) error {
	c.logger.Info("Adding comment to task %s: %s", taskID, comment)

	c.logger.Info("Successfully added comment to task %s", taskID)
	return nil
}

func (c *clickUpClient) AssignTask(taskID string, userID int) error {
	c.logger.Info("Assigning task %s to user %d", taskID, userID)

	c.logger.Info("Successfully assigned task %s", taskID)
	return nil
}
