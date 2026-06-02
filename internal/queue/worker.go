package queue

import (
	"context"
	"encoding/json"

	"github.com/hibiken/asynq"
	"go-crud-app/config"
	"go-crud-app/internal/mail"
)

func HandleWelcomeEmailTask(mailer *mail.Mailer, cfg config.Config) asynq.HandlerFunc {
	return func(ctx context.Context, task *asynq.Task) error {
		var p WelcomeEmailPayload
		if err := json.Unmarshal(task.Payload(), &p); err != nil {
			return err
		}
		return mailer.SendTemplate(p.Email, "Welcome to "+cfg.AppName, "welcome.html", map[string]any{"Name": p.Name, "Email": p.Email, "AppName": cfg.AppName})
	}
}
