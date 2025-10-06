package service

import (
	"context"
	"errors"

	"github.com/lissoxha/apiproject/internal/model"
	"github.com/lissoxha/apiproject/internal/repository"
)

type TaskService interface {
	Create(ctx context.Context, userID uint, title, description string, status model.TaskStatus) (*model.Task, error)
	Get(ctx context.Context, userID, id uint) (*model.Task, error)
	Update(ctx context.Context, userID, id uint, title, description string, status model.TaskStatus) (*model.Task, error)
	Delete(ctx context.Context, userID, id uint) error
	List(ctx context.Context, userID uint, status *model.TaskStatus, query *string) ([]model.Task, error)
}

type taskService struct{ tasks repository.TaskRepository }

func NewTaskService(tasks repository.TaskRepository) TaskService {
	return &taskService{tasks: tasks}
}

func (s *taskService) Create(ctx context.Context, userID uint, title, description string, status model.TaskStatus) (*model.Task, error) {
	if title == "" {
		return nil, errors.New("title is required")
	}
	t := &model.Task{UserID: userID, Title: title, Description: description, Status: status}
	return t, s.tasks.Create(ctx, t)
}

func (s *taskService) Get(ctx context.Context, userID, id uint) (*model.Task, error) {
	return s.tasks.GetByID(ctx, userID, id)
}

func (s *taskService) Update(ctx context.Context, userID, id uint, title, description string, status model.TaskStatus) (*model.Task, error) {
	t, err := s.tasks.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if title != "" {
		t.Title = title
	}
	t.Description = description
	if status != "" {
		t.Status = status
	}
	return t, s.tasks.Update(ctx, t)
}

func (s *taskService) Delete(ctx context.Context, userID, id uint) error {
	return s.tasks.Delete(ctx, userID, id)
}

func (s *taskService) List(ctx context.Context, userID uint, status *model.TaskStatus, query *string) ([]model.Task, error) {
	return s.tasks.List(ctx, userID, repository.TaskFilter{Status: status, Query: query})
}
