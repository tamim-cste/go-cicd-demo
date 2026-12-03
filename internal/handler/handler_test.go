package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/farman-arefin-tamim/go-cicd-demo/internal/task"
)

type fakeStore struct {
	tasks []task.Task
	err   error
}

func (f *fakeStore) Create(_ context.Context, title string) (task.Task, error) {
	if f.err != nil {
		return task.Task{}, f.err
	}
	t := task.Task{ID: int64(len(f.tasks) + 1), Title: title, CreatedAt: time.Now()}
	f.tasks = append(f.tasks, t)
	return t, nil
}

func (f *fakeStore) List(_ context.Context) ([]task.Task, error) {
	return f.tasks, f.err
}

func TestEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantStatus int
		wantBody   string
	}{
		{"health check", "/health", http.StatusOK, `{"status":"ok"}`},
		{"hello default", "/hello", http.StatusOK, `{"message":"Hello, World!"}`},
		{"hello with name", "/hello?name=Shamim", http.StatusOK, `{"message":"Hello, Shamim!"}`},
		{"unknown route", "/nope", http.StatusNotFound, "404 page not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()

			NewRouter(&fakeStore{}).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}

func TestCreateTask(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		storeErr   error
		wantStatus int
	}{
		{"valid", `{"title":"Learn CI/CD"}`, nil, http.StatusCreated},
		{"blank title", `{"title":"   "}`, nil, http.StatusBadRequest},
		{"invalid json", `{bad`, nil, http.StatusBadRequest},
		{"store failure", `{"title":"x"}`, errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			NewRouter(&fakeStore{err: tt.storeErr}).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestListTasks(t *testing.T) {
	t.Run("empty store returns []", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/tasks", nil)

		NewRouter(&fakeStore{}).ServeHTTP(rec, req)

		if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
			t.Errorf("body = %q, want []", got)
		}
	})

	t.Run("returns stored tasks", func(t *testing.T) {
		store := &fakeStore{tasks: []task.Task{{ID: 1, Title: "Write tests"}}}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/tasks", nil)

		NewRouter(store).ServeHTTP(rec, req)

		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Write tests") {
			t.Errorf("unexpected response: %d %s", rec.Code, rec.Body.String())
		}
	})
}
