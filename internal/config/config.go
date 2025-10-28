package config

import (
	"flag"
	"log"
	"strconv"
	"xvsp-back/external/httpserver"
	"xvsp-back/internal/repository/postgres"
)

type Config struct {
	PGconf   postgres.Config
	HTTPconf httpserver.Config
}

var pgdsn = flag.String("pgdsn", "", "DSN for postgres connection")
var port = flag.String("port", "9999", "http port for this server")

func LoadConfig() Config {
	flag.Parse()

	if *pgdsn == "" {
		log.Fatal("No dsn")
	}

	pgconf := postgres.Config{
		DSN: *pgdsn,
	}

	num, err := strconv.Atoi(*port)
	if err != nil || num < 100 {
		log.Fatal("incorrect port")
	}

	httpconf := httpserver.Config{
		Port: *port,
	}
	
	return Config{
		PGconf:   pgconf,
		HTTPconf: httpconf,
	}
}
