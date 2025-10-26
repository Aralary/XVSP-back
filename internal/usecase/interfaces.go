package usecase

type Postgres interface {
	GetUser()
	GetUsers()
	AddUser()
	DeleteUser()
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
	AddUser()
	DeleteUser()
	CommitChanges()
}