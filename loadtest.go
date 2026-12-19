// Package loadtest executa testes de carga HTTP e consolida os resultados.
package loadtest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Config define os parâmetros de uma execução.
type Config struct {
	URL         string
	Requests    int
	Concurrency int
	Timeout     time.Duration // timeout por requisição
}

// Validate verifica se a configuração é utilizável.
func (c Config) Validate() error {
	if c.URL == "" {
		return errors.New("--url é obrigatório")
	}
	if c.Requests <= 0 {
		return errors.New("--requests deve ser maior que zero")
	}
	if c.Concurrency <= 0 {
		return errors.New("--concurrency deve ser maior que zero")
	}
	return nil
}

// Report contém o resultado consolidado da execução.
type Report struct {
	TotalTime     time.Duration
	TotalRequests int
	// StatusCounts mapeia código HTTP -> quantidade.
	StatusCounts map[int]int
	// Errors é a quantidade de requisições que falharam sem resposta HTTP
	// (timeout, DNS, conexão recusada etc.).
	Errors int
}

// Status200 retorna a quantidade de respostas HTTP 200.
func (r Report) Status200() int { return r.StatusCounts[http.StatusOK] }

// Run dispara exatamente cfg.Requests requisições usando no máximo
// cfg.Concurrency workers simultâneos.
func Run(ctx context.Context, cfg Config) (Report, error) {
	if err := cfg.Validate(); err != nil {
		return Report{}, err
	}

	// Nunca mais workers do que requisições.
	workers := cfg.Concurrency
	if workers > cfg.Requests {
		workers = cfg.Requests
	}

	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        workers,
		MaxIdleConnsPerHost: workers,
		IdleConnTimeout:     90 * time.Second,
	}
	client := &http.Client{Transport: transport, Timeout: cfg.Timeout}
	defer transport.CloseIdleConnections()

	// Cada worker acumula seus próprios resultados (sem lock no caminho
	// quente); a consolidação acontece no final.
	type partial struct {
		counts map[int]int
		errors int
	}
	results := make([]partial, workers)

	jobs := make(chan struct{})
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < workers; i++ {
		results[i] = partial{counts: make(map[int]int)}
		wg.Add(1)
		go func(p *partial) {
			defer wg.Done()
			for range jobs {
				status, err := doRequest(ctx, client, cfg.URL)
				if err != nil {
					p.errors++
					continue
				}
				p.counts[status]++
			}
		}(&results[i])
	}

	// Alimenta exatamente cfg.Requests jobs.
	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)
	wg.Wait()

	report := Report{
		TotalTime:     time.Since(start),
		TotalRequests: cfg.Requests,
		StatusCounts:  make(map[int]int),
	}
	for _, p := range results {
		report.Errors += p.errors
		for code, n := range p.counts {
			report.StatusCounts[code] += n
		}
	}
	return report, nil
}

func doRequest(ctx context.Context, client *http.Client, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	// Consome o corpo para permitir o reuso da conexão (keep-alive).
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

// Print escreve o relatório em w.
func (r Report) Print(w io.Writer) {
	fmt.Fprintln(w, "========== Relatório do Teste de Carga ==========")
	fmt.Fprintf(w, "Tempo total gasto:          %s\n", r.TotalTime.Round(time.Millisecond))
	fmt.Fprintf(w, "Total de requests:          %d\n", r.TotalRequests)
	fmt.Fprintf(w, "Requests com status 200:    %d\n", r.Status200())

	codes := make([]int, 0, len(r.StatusCounts))
	for code := range r.StatusCounts {
		if code != http.StatusOK {
			codes = append(codes, code)
		}
	}
	sort.Ints(codes)

	fmt.Fprintln(w, "Distribuição de outros status:")
	if len(codes) == 0 && r.Errors == 0 {
		fmt.Fprintln(w, "  (nenhum)")
	}
	for _, code := range codes {
		fmt.Fprintf(w, "  %d %-24s %d\n", code, http.StatusText(code), r.StatusCounts[code])
	}
	if r.Errors > 0 {
		fmt.Fprintf(w, "  %-28s %d\n", "Erros (sem resposta HTTP)", r.Errors)
	}

	if secs := r.TotalTime.Seconds(); secs > 0 {
		fmt.Fprintf(w, "Throughput:                 %.2f req/s\n", float64(r.TotalRequests)/secs)
	}
	fmt.Fprintln(w, "=================================================")
}
