package main

import (
	"context"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/seu-usuario/loadtester/internal/loadtest"
)

func main() {
	var cfg loadtest.Config

	flag.StringVar(&cfg.URL, "url", "", "URL do serviço a ser testado (obrigatório)")
	flag.IntVar(&cfg.Requests, "requests", 0, "número total de requisições (obrigatório)")
	flag.IntVar(&cfg.Concurrency, "concurrency", 0, "número de chamadas simultâneas (obrigatório)")
	flag.DurationVar(&cfg.Timeout, "timeout", 30*time.Second, "timeout por requisição")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: %s --url=<url> --requests=<n> --concurrency=<n> [--timeout=30s]\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		flag.Usage()
		os.Exit(2)
	}
	if u, err := url.ParseRequestURI(cfg.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		fmt.Fprintln(os.Stderr, "erro: --url deve ser uma URL http(s) válida, ex.: http://google.com")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Printf("Iniciando teste: url=%s requests=%d concurrency=%d\n", cfg.URL, cfg.Requests, cfg.Concurrency)

	report, err := loadtest.Run(ctx, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	report.Print(os.Stdout)
}
