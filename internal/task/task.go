package task

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

var ErrInvalidTitle = errors.New("title must be 1 to 100 characters")

func ValidateTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	n := utf8.RuneCountInString(title)
	if n < 1 || n > 100 {
		return "", ErrInvalidTitle
	}
	return title, nil
}

type Store interface {
	Create(ctx context.Context, title string) (Task, error)
	List(ctx context.Context) ([]Task, error)
}
