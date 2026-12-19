package loadtest

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunCumpreNumeroExatoDeRequests(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	rep, err := Run(context.Background(), Config{URL: srv.URL, Requests: 137, Concurrency: 10, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt64(&hits); got != 137 {
		t.Fatalf("servidor recebeu %d requests, esperado 137", got)
	}
	if rep.Status200() != 137 || rep.TotalRequests != 137 {
		t.Fatalf("relatório inesperado: %+v", rep)
	}
}

func TestRunDistribuiStatus(t *testing.T) {
	var n int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt64(&n, 1)%2 == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	rep, err := Run(context.Background(), Config{URL: srv.URL, Requests: 100, Concurrency: 7, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Status200() != 50 || rep.StatusCounts[500] != 50 {
		t.Fatalf("distribuição inesperada: %+v", rep.StatusCounts)
	}
}

func TestRunConcurrenciaMaiorQueRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer srv.Close()

	rep, err := Run(context.Background(), Config{URL: srv.URL, Requests: 3, Concurrency: 50, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Status200() != 3 {
		t.Fatalf("esperado 3 respostas 200, obtido %d", rep.Status200())
	}
}

func TestRunContaErrosDeConexao(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	url := srv.URL
	srv.Close() // porta fechada

	rep, err := Run(context.Background(), Config{URL: url, Requests: 5, Concurrency: 2, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Errors != 5 {
		t.Fatalf("esperado 5 erros, obtido %d", rep.Errors)
	}
}

func TestValidate(t *testing.T) {
	cases := []Config{
		{URL: "", Requests: 1, Concurrency: 1},
		{URL: "http://x", Requests: 0, Concurrency: 1},
		{URL: "http://x", Requests: 1, Concurrency: 0},
	}
	for _, c := range cases {
		if err := c.Validate(); err == nil {
			t.Errorf("esperava erro para %+v", c)
		}
	}
}

func TestPrint(t *testing.T) {
	rep := Report{
		TotalTime:     2 * time.Second,
		TotalRequests: 10,
		StatusCounts:  map[int]int{200: 7, 404: 2},
		Errors:        1,
	}
	var buf bytes.Buffer
	rep.Print(&buf)
	out := buf.String()
	for _, want := range []string{"Total de requests:          10", "status 200:    7", "404", "Erros"} {
		if !strings.Contains(out, want) {
			t.Errorf("saída não contém %q:\n%s", want, out)
		}
	}
}
