package http

import (
	"io"
	"net/http"
)

// Get reports that the API is available.
func (Handler) Get(w http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(w, "shop API v1\n")
}
