package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

func main() {
	client := &http.Client{Timeout: 3 * time.Second}
	resultCount := 0
	erros := 0
	results := make(map[int]int)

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

	for i := 0; i < *requests; i++ {
		statusCode, err := callRequest(client, *serviceUrl)
		resultCount++
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			erros++
			continue
		}
		results[statusCode]++
	}

	for statusCode, count := range results {
		fmt.Printf("[%d]: %d\n", statusCode, count)
	}
	fmt.Printf("erros: %d\n", erros)
	fmt.Printf("soma: %d", resultCount)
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
