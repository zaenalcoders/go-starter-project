package queue

import (
	"encoding/json"
	"github.com/hibiken/asynq"
)

const TypeSendWelcomeEmail = "email:welcome"

type WelcomeEmailPayload struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewWelcomeEmailTask(name, email string) (*asynq.Task, error) {
	payload, err := json.Marshal(WelcomeEmailPayload{Name: name, Email: email})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeSendWelcomeEmail, payload, asynq.MaxRetry(5)), nil
}
