package config

import (
	"xvsp-back/external/httpserver"
	"xvsp-back/internal/repository/postgres"
)
type Config struct {
	PGconf postgres.Config
	HTTPconf httpserver.Config
}