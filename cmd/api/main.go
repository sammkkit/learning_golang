package main

import (
	"log"
	"social_go/internal/db"
	"social_go/internal/env"
	"social_go/internal/store"
	"strconv"
	"time"
)

func main() {
	maxOpenConns, _ := strconv.Atoi(env.GetEnv("DB_MAX_OPEN_CONNS", "25"))
	maxIdleConns, _ := strconv.Atoi(env.GetEnv("DB_MAX_IDLE_CONNS", "25"))
	maxIdleTime, _ := time.ParseDuration(env.GetEnv("DB_MAX_IDLE_TIME", "15m"))

	cfg := config{
		add: env.GetEnv("ADDR", ":8080"),
		db: dbConfig{
			addr: env.GetEnv(
				"DB_ADDR",
				"postgres://samkit:password@localhost:5433/mydb?sslmode=disable",
			), maxOpenConns: maxOpenConns,
			maxIdleConns: maxIdleConns,
			maxIdleTime:  maxIdleTime,
		},
	}
	db, err := db.NewDb(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.maxIdleTime)
	defer db.Close()
	if err != nil {
		log.Fatal(err)
	}
	store := store.NewStorage(db)
	app := &application{
		config: cfg,
		store:  store,
	}
	app.run(app.mount())
}
