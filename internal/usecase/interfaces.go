package usecase

import (
	"xvsp-back/internal/entity"

	"github.com/google/uuid"
)

type Postgres interface {
	AddUser(user entity.User) error

	GetUsers() []entity.User
	GetUserByEmail(email string) entity.User
	GetUserByToken(token uuid.UUID) entity.User

	DeleteUserByEmail(email string) error
	DeleteUserByToken(token uuid.UUID) error
}

type Logger interface {
	Debug(args ...interface{})
	Info(args ...interface{})
	Warning(args ...interface{})
	Error(args ...interface{})
	Fatal(args ...interface{})

	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warningf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
}

type SettingFileChanger interface {
	AddUser(user entity.User) error
	DeleteUser(user entity.User) error
	GetUsers() []entity.User
	CommitChanges() error
}
