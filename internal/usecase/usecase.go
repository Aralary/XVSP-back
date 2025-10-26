package usecase

type UseCase struct {
	postgres Postgres
	logger   Logger
	sfc      SettingFileChanger
}

func New(pg Postgres, log Logger, fc SettingFileChanger) *UseCase {
	return &UseCase{
		postgres: pg,
		logger:   log,
		sfc:      fc,
	}
}
