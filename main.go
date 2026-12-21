package main

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
)

func main() {
	serviceUrl := flag.String("url", "", "A URL do serviço a ser consultado")
	requests := flag.Int("requests", 0, "O número de requesições a serem realizadas")
	concurrency := flag.Int("concurrency", 0, "Quantas chamadas em paralelo que irão serem feitas")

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

	fmt.Printf("url: %s\n", *serviceUrl)
	fmt.Printf("requests: %d\n", *requests)
	fmt.Printf("concurrency: %d\n", *concurrency)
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
