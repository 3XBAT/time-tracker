package service

import (
	"errors"
	"github.com/3XBAT/time-tracker/internal/domain/models"
	"github.com/3XBAT/time-tracker/internal/storage"
	"go.uber.org/zap"
)

type TaskService struct {
	storage storage.TaskProvider
	log     *zap.SugaredLogger
}

func NewTaskService(s storage.TaskProvider, log *zap.SugaredLogger) *TaskService {
	return &TaskService{
		storage: s,
		log:     log,
	}
}

func (ts *TaskService) Create(input models.InputTaskCreate) (int, error) {
	const op = "service.task.Create"

	log := ts.log.With("op", op)

	log.Debugw("received request to create task", "input", input)
	log.Info("starting create task")

	id, err := ts.storage.Create(input)
	if err != nil {
		log.Warnw("failed creating task", "error", err)
		return id, err
	}

	log.Debugw("successfully created task", "id", id)
	log.Info("task created")

	return id, nil
}

func (ts *TaskService) Update(task models.InputTaskUpdate) error {
	const op = "service.task.Update"

	log := ts.log.With("op", op)

	log.Debugw("received request to update task", "task", task)
	log.Info("trying to update task")

	err := ts.storage.Update(task)
	if err != nil {
		if errors.Is(err, storage.ErrTaskEnded) {
			log.Warn(err.Error())
			return err
		}
		if errors.Is(err, storage.ErrTaskNotFound) {
			log.Warn(err.Error())
			return err
		}
		log.Warnw("failed updating task", "error", err)
		return err
	}

	log.Debugw("successfully updated task", "task", task)
	log.Info("task updated successfully")

	return err
}

func (ts *TaskService) Delete(task models.InputTaskDelete) error {
	const op = "service.task.Delete"

	log := ts.log.With("op", op)

	log.Debugw("Received request to delete task", "task", task)
	log.Info("trying to delete task")

	err := ts.storage.Delete(task)
	if err != nil {
		log.Warnw("failed deleting task", "error", err)
	}

	log.Debugw("successfully deleted task", "task", task)
	log.Info("task deleted")

	return err
}

func (ts *TaskService) Tasks(input models.InputTask) ([]models.OutputTask, error) {
	const op = "service.task.Tasks"

	log := ts.log.With("op", op)

	log.Debugw("received request to get tasks", "input", input)
	log.Info("trying to get tasks")

	tasks, err := ts.storage.Tasks(input)
	if err != nil {
		log.Warnw("failed getting tasks", "error", err)
		return nil, err
	}

	log.Debugw("successfully retrieved tasks", "count", len(tasks))
	log.Info("getting tasks successfully")
	return tasks, nil
}
