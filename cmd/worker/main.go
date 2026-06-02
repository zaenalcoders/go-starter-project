package main

import (
	"log"

	"github.com/hibiken/asynq"
	"go-crud-app/config"
	"go-crud-app/internal/mail"
	"go-crud-app/internal/queue"
)

func main() {
	cfg := config.Load()
	mailer := mail.NewMailer(cfg)

	srv := asynq.NewServer(asynq.RedisClientOpt{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB}, asynq.Config{Concurrency: 5})
	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TypeSendWelcomeEmail, queue.HandleWelcomeEmailTask(mailer, cfg))

	log.Println("Queue worker running")
	if err := srv.Run(mux); err != nil {
		log.Fatal(err)
	}
}
