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

func main() {
	serviceUrl := flag.String("url", "", "A URL do serviço a ser consultado")
	requests := flag.Int("requests", 0, "O número de requisições a serem realizadas")
	concurrency := flag.Int("concurrency", 0, "Quantas chamadas em paralelo")

	flag.Parse()

	if err := isValidURL(*serviceUrl); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	if err := validateRequests(*requests); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	if err := validateConcurrency(*concurrency); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	if *concurrency > *requests {
		fmt.Fprintln(os.Stderr, "erro: O número de chamadas em paralelo é maior do que o de requisições")
		os.Exit(1)
	}

	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: *concurrency},
	}
	resultCount := 0
	erros := 0
	tasks := make(chan int)
	resultados := make(chan RequestResult)
	results := make(map[int]int)
	wg := sync.WaitGroup{}

	start := time.Now()
	go publish(tasks, *requests)

	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range tasks {
				statusCode, err := callRequest(client, *serviceUrl)
				resultados <- RequestResult{statusCode: statusCode, error: err}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultados)
	}()

	for resultado := range resultados {
		resultCount++
		if resultado.error != nil {
			fmt.Fprintln(os.Stderr, resultado.error)
			erros++
			continue
		}
		results[resultado.statusCode]++
	}

	elapsed := time.Since(start)

	fmt.Println("Relatório")
	fmt.Printf("Tempo total: %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Total de requests: %d\n", resultCount)
	fmt.Printf("Status 200: %d\n", results[http.StatusOK])
	codes := slices.Sorted(maps.Keys(results))
	for _, code := range codes {
		if code == http.StatusOK {
			continue
		}
		fmt.Printf("Status %d: %d\n", code, results[code])
	}
	fmt.Printf("Erros (sem respostas): %d\n", erros)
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
