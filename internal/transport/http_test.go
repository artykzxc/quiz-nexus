package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	for role, handler := range map[string]http.Handler{"admin": Admin(), "player": Player()} {
		t.Run(role, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/health", nil))
			var data map[string]string
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || data["gateway"] != role || data["status"] != "ok" {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
			}
		})
	}
}
func TestPlayerHasNoQuizAPI(t *testing.T) {
	for _, method := range []string{"GET", "POST", "DELETE"} {
		w := httptest.NewRecorder()
		Player().ServeHTTP(w, httptest.NewRequest(method, "/api/quizzes", nil))
		if w.Code != 404 {
			t.Fatalf("unexpected status %d", w.Code)
		}
	}
}
