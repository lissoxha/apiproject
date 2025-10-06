package repository

import (
	"context"

	"github.com/lissoxha/apiproject/internal/model"
	"gorm.io/gorm"
)

type TaskFilter struct {
	Status *model.TaskStatus
	Query  *string
}

type TaskRepository interface {
	Create(ctx context.Context, t *model.Task) error
	GetByID(ctx context.Context, userID, id uint) (*model.Task, error)
	Update(ctx context.Context, t *model.Task) error
	Delete(ctx context.Context, userID, id uint) error
	List(ctx context.Context, userID uint, f TaskFilter) ([]model.Task, error)
}

type taskRepository struct{ db *gorm.DB }

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, t *model.Task) error {
	return WithContext(r.db, ctx).Create(t).Error
}

func (r *taskRepository) GetByID(ctx context.Context, userID, id uint) (*model.Task, error) {
	var t model.Task
	err := WithContext(r.db, ctx).Where("id = ? AND user_id = ?", id, userID).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *taskRepository) Update(ctx context.Context, t *model.Task) error {
	return WithContext(r.db, ctx).Save(t).Error
}

func (r *taskRepository) Delete(ctx context.Context, userID, id uint) error {
	return WithContext(r.db, ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&model.Task{}).Error
}

func (r *taskRepository) List(ctx context.Context, userID uint, f TaskFilter) ([]model.Task, error) {
	q := WithContext(r.db, ctx).Model(&model.Task{}).Where("user_id = ?", userID)
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	if f.Query != nil && *f.Query != "" {
		like := "%" + *f.Query + "%"
		q = q.Where("title ILIKE ? OR description ILIKE ?", like, like)
	}
	var tasks []model.Task
	if err := q.Order("created_at DESC").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}
