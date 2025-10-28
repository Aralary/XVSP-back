package app

import (
	"log"
	"xvsp-back/external/httpserver"
	"xvsp-back/internal/config"
	"xvsp-back/internal/controller/http/v1"
	"xvsp-back/internal/repository/filechanger"
	"xvsp-back/internal/repository/postgres"
	"xvsp-back/internal/usecase"

	"github.com/sirupsen/logrus"
)

func Run() {
	config := config.LoadConfig()

	// Настраиваем логгер если нужно
	logger := logrus.New()

	// pgclient
	pgclient, err := postgres.New(config.PGconf)
	if err != nil {
		log.Fatal("postgres connection error:", err)
	}

	// settingsFileChanger
	sfc := filechanger.New()

	// собираем usecase
	uc := usecase.New(pgclient, logger, sfc)

	// собираем и запускаем сервер
	router := http.Router(uc)
	server := httpserver.New(router, config.HTTPconf)
	server.Run()
}
