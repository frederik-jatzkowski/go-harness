package http_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	shophttp "example.com/shop/internal/presentation/http"
	"example.com/shop/internal/store"
)

func TestRoutes(t *testing.T) {
	mux := http.NewServeMux()
	shophttp.NewHandler(store.New()).Register(mux)
	for _, step := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"GET", "/api/v1", "", 200, "shop API v1"},
		{"POST", "/api/v1/orders", `{"customer":"Ada"}`, 201, `"id":"1"`},
		{"POST", "/api/v1/orders/1/lines", `{"product":"tea","quantity":2}`, 204, ""},
		{"GET", "/api/v1/orders/1", "", 200, `"lines":1`},
		{"GET", "/api/v1/orders", "", 200, `"customer":"Ada"`},
		{"GET", "/api/v1/orders/2", "", 404, "order not found"},
		{"DELETE", "/api/v1/orders/1", "", 405, ""},
	} {
		request := httptest.NewRequest(step.method, step.path, strings.NewReader(step.body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != step.status || !strings.Contains(response.Body.String(), step.want) {
			t.Errorf("%s %s: status %d, body %s", step.method, step.path, response.Code, response.Body)
		}
	}
}
