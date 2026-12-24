package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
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

	for statusCode, count := range results {
		fmt.Printf("[%d]: %d\n", statusCode, count)
	}
	fmt.Printf("erros: %d\n", erros)
	fmt.Printf("soma: %d\n", resultCount)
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
