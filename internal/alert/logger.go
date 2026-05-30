package alert

import (
	"context"
	"log"

	"gowatch/internal/model"
)

type Storage interface {
	InsertAlert(ctx context.Context, alert model.Alert) error
}

type Logger struct {
	store Storage
}

func NewLogger(store Storage) *Logger {
	return &Logger{store: store}
}

func (l *Logger) Send(ctx context.Context, a model.Alert) error {
	log.Printf("ALERT level=%s target_id=%d target_name=%s rule=%s message=%s", a.Level, a.TargetID, a.TargetName, a.RuleName, a.Message)
	if l.store == nil {
		return nil
	}
	return l.store.InsertAlert(ctx, a)
}
