package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAddTodoHandler(t *testing.T) {
	tests := []struct {
		name   string
		method string
		text   string
		status int
	}{
		{"incident input", http.MethodPost, "bugbug", http.StatusOK},
		{"shortest affected prefix", http.MethodPost, "bug!", http.StatusOK},
		{"exact prefix", http.MethodPost, "bug", http.StatusOK},
		{"regular text", http.MethodPost, "buy milk", http.StatusOK},
		{"empty text", http.MethodPost, "", http.StatusBadRequest},
		{"wrong method", http.MethodGet, "bugbug", http.StatusMethodNotAllowed},
	}

	originalStore := store
	t.Cleanup(func() { store = originalStore })
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store = NewTodoStore()
			form := url.Values{"text": {tc.text}}
			req := httptest.NewRequest(tc.method, "/todos/add", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()

			addTodoHandler(response, req)

			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d; body = %q", response.Code, tc.status, response.Body.String())
			}
			todos := store.GetTodos()
			if tc.status != http.StatusOK {
				if len(todos) != 0 {
					t.Fatalf("invalid request added todos: %+v", todos)
				}
				return
			}
			if len(todos) != 1 || todos[0].Text != tc.text {
				t.Fatalf("stored todos = %+v, want one with text %q", todos, tc.text)
			}
			if !strings.Contains(response.Body.String(), tc.text) {
				t.Errorf("response does not contain %q: %s", tc.text, response.Body.String())
			}
		})
	}
}
