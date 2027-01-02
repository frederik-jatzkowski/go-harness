package payments_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"example.com/shop/internal/infrastructure/http/payments"
	"example.com/shop/internal/infrastructure/http/payments/invoices/dto"
)

func TestInvoices(t *testing.T) {
	remote := http.NewServeMux()
	remote.HandleFunc("POST /invoices", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"7","cents":500}`)
	})
	remote.HandleFunc("GET /invoices/7", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"id":"7","cents":500}`)
	})
	remote.HandleFunc("POST /invoices/7/refunds", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(remote)
	defer server.Close()
	base, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	client := payments.NewClient(server.Client(), base)
	created, err := client.Invoices.Post(t.Context(), dto.CreateInvoice{Cents: 500})
	if err != nil || created.ID != "7" {
		t.Fatalf("created %+v, error %v", created, err)
	}
	if read, err := client.Invoices.ByID.Get(t.Context(), created.ID); err != nil || read != created {
		t.Errorf("read %+v, error %v", read, err)
	}
	if err := client.Invoices.ByID.Refunds.Post(t.Context(), created.ID); err != nil {
		t.Error(err)
	}
	if _, err := client.Invoices.ByID.Get(t.Context(), "8"); err == nil {
		t.Error("want an error for an unknown invoice")
	}
}
