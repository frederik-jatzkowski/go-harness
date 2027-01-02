// Command server serves the shop API.
package main

import (
	"log"
	"net/http"

	shophttp "example.com/shop/internal/presentation/http"
	"example.com/shop/internal/store"
)

func main() {
	mux := http.NewServeMux()
	shophttp.NewHandler(store.New()).Register(mux)
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
