package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sync"
	"time"
)

type RequestResult struct {
	statusCode int
	error      error
}

type Report struct {
	executionTime time.Duration
	requestsCount int
	errorsCount   int
	statusCount   map[int]int
}

func main() {
	serviceUrl := flag.String("url", "", "A URL do serviço a ser consultado")
	totalRequests := flag.Int("requests", 0, "O número de requisições a serem realizadas")
	concurrency := flag.Int("concurrency", 0, "Quantas chamadas em paralelo")

	flag.Parse()

	if err := isValidURL(*serviceUrl); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	if err := validateRequests(*totalRequests); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	if err := validateConcurrency(*concurrency); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	if *concurrency > *totalRequests {
		fmt.Fprintln(os.Stderr, "erro: O número de chamadas em paralelo é maior do que o de requisições")
		os.Exit(1)
	}

	report := runTest(*serviceUrl, *totalRequests, *concurrency)
	printReport(report)
}

func runTest(serviceUrl string, totalRequests, concurrency int) Report {
	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: concurrency},
	}
	tasks := make(chan int)
	result := make(chan RequestResult)
	wg := sync.WaitGroup{}
	report := Report{}
	report.statusCount = make(map[int]int)

	start := time.Now()
	go publish(tasks, totalRequests)

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range tasks {
				statusCode, err := callRequest(client, serviceUrl)
				result <- RequestResult{statusCode: statusCode, error: err}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	for r := range result {
		report.requestsCount++
		if r.error != nil {
			fmt.Fprintln(os.Stderr, r.error)
			report.errorsCount++
			continue
		}
		report.statusCount[r.statusCode]++
	}

	report.executionTime = time.Since(start)

	return report
}

func printReport(report Report) {
	fmt.Println("Relatório")
	fmt.Printf("Tempo total: %s\n", report.executionTime.Round(time.Millisecond))
	fmt.Printf("Total de requests: %d\n", report.requestsCount)
	fmt.Printf("Status 200: %d\n", report.statusCount[http.StatusOK])
	codes := slices.Sorted(maps.Keys(report.statusCount))
	for _, code := range codes {
		if code == http.StatusOK {
			continue
		}
		fmt.Printf("Status %d: %d\n", code, report.statusCount[code])
	}
	fmt.Printf("Erros (sem respostas): %d\n", report.errorsCount)
}

func publish(ch chan<- int, requests int) {
	for i := 1; i <= requests; i++ {
		ch <- i
	}
	close(ch)
}

func callRequest(client *http.Client, requestUrl string) (int, error) {
	resp, err := client.Get(requestUrl)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	return resp.StatusCode, nil
}

func isValidURL(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return errors.New("URL inválida")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("Esperado começar com http:// ou https://")
	}
	if u.Host == "" {
		return errors.New("Host vazio")
	}
	return nil
}

func validateRequests(request int) error {
	if request <= 0 {
		return errors.New("Número de requests não pode ser menor ou igual a 0")
	}
	return nil
}

func validateConcurrency(concurrency int) error {
	if concurrency <= 0 {
		return errors.New("Número de chamadas simultâneas não pode ser menor ou igual a 0")
	}
	return nil
}
