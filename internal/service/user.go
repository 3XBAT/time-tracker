package service

import (
	"errors"
	"fmt"
	api2 "github.com/3XBAT/time-tracker/internal/api"
	"github.com/3XBAT/time-tracker/internal/config"
	"github.com/3XBAT/time-tracker/internal/domain/models"
	"github.com/3XBAT/time-tracker/internal/storage"
	"go.uber.org/zap"
	"strings"
)

type UserService struct {
	storage storage.UserProvider
	log     *zap.SugaredLogger
}

func NewUserService(s storage.UserProvider, log *zap.SugaredLogger) *UserService {
	return &UserService{
		storage: s,
		log:     log,
	}
}

func (us *UserService) Users(params models.QueryParams) ([]models.User, error) {
	const op = "service.user.Users"
	log := us.log.With("op", op)

	log.Debugw("Received request with params", "params", params)
	log.Info("attempting to get users")

	users, err := us.storage.Users(params)
	if err != nil {
		log.Warn(err.Error())
		return nil, err
	}

	log.Debugw("Successfully retrieved users", "users", users)
	log.Info("getting users was successful")
	return users, nil
}

func (us *UserService) UserById(id int) (models.User, error) {
	const op = "service.user.UserById"
	log := us.log.With("op", op)

	log.Debugw("Received request for user ID", "id", id)
	log.Info("attempting to get user")

	user, err := us.storage.UserByID(id)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			log.Warn(err.Error())
			return models.User{}, err
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	log.Debugw("Successfully retrieved user", "user", user)
	log.Info("getting user was successful")

	return user, nil
}

func (us *UserService) Create(passportNumber string) (id int, err error) {
	const op = "service.user.CreateUser"
	log := us.log.With("op", op)

	log.Debugw("Received request to create user with passport number", "passportNumber", passportNumber)
	log.Info("attempting to get user info")

	psprtParams := strings.Split(passportNumber, " ")

	cfg := config.MustLoad()
	api := api2.NewApiClient(&cfg)

	user, err := api.UserInfo(psprtParams[0], psprtParams[1])
	if err != nil {
		log.Error(err.Error())
		return 0, err
	}
	if _, err := us.storage.UserByID(user.ID); err == nil {
		log.Error(err.Error())
		return 0, storage.ErrUserExists
	}

	id, err = us.storage.Create(*user)
	if err != nil {
		log.Error(err.Error())
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	log.Debugw("Successfully created user", "id", id)
	log.Info("creating user was successful")

	return id, nil
}

func (us *UserService) Update(user models.UpdateUserInput, id int) error {
	const op = "service.user.UpdateUser"
	log := us.log.With("op", op)

	log.Debugw("Received request to update user", "user", user, "id", id)

	if _, err := us.storage.UserByID(id); err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			log.Warn(err.Error())
			return err
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("attempting to update user")

	err := us.storage.Update(user, id)
	if err != nil {
		log.Error(err.Error())
		return err
	}

	log.Debugw("Successfully updated user", "id", id)
	log.Info("updating user was successful")
	return nil
}

func (us *UserService) Delete(id int) error {
	const op = "service.user.Delete"
	log := us.log.With("op", op)

	log.Debugw("Received request to delete user", "id", id)
	log.Info("attempting to delete user")

	if _, err := us.storage.UserByID(id); err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			log.Info(err.Error())
			return err
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	err := us.storage.Delete(id)
	if err != nil {
		log.Error("error deleting user: " + err.Error())
		return err
	}

	log.Debugw("Successfully deleted user", "id", id)
	log.Info("deleting user was successful")
	return nil
}
