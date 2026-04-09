package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	urlStr := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 0, "Número total de requisições a serem realizadas")
	concurrency := flag.Int("concurrency", 0, "Número de chamadas simultâneas")
	flag.Parse()

	if *urlStr == "" || *requests <= 0 || *concurrency <= 0 {
		fmt.Println("Erro: Parâmetros inválidos ou ausentes.")
		fmt.Println("Uso correto: --url=<url> --requests=<numero> --concurrency=<numero>")
		os.Exit(1)
	}

	if *concurrency > *requests {
		*concurrency = *requests
	}

	fmt.Printf("Iniciando teste de carga em %s...\n", *urlStr)
	fmt.Printf("Total de Requisições: %d | Concorrência: %d\n", *requests, *concurrency)

	jobs := make(chan struct{}, *requests)
	results := make(chan int, *requests)
	var wg sync.WaitGroup

	client := &http.Client{Timeout: 15 * time.Second}

	startTime := time.Now()

	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				resp, err := client.Get(*urlStr)
				if err != nil {
					results <- 0
					continue
				}
				results <- resp.StatusCode
				resp.Body.Close()
			}
		}()
	}

	for i := 0; i < *requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	wg.Wait()
	close(results)

	totalTime := time.Since(startTime)

	statusCounts := make(map[int]int)
	successCount := 0

	for status := range results {
		statusCounts[status]++
		if status == 200 {
			successCount++
		}
	}

	fmt.Println("\n========================================")
	fmt.Println("          RELATÓRIO DE EXECUÇÃO         ")
	fmt.Println("========================================")
	fmt.Printf("Tempo total gasto:      %v\n", totalTime)
	fmt.Printf("Total de requests:      %d\n", *requests)
	fmt.Printf("Requests c/ status 200: %d\n", successCount)
	fmt.Println("----------------------------------------")
	fmt.Println("Distribuição de Status HTTP:")

	for status, count := range statusCounts {
		if status == 0 {
			fmt.Printf("- Erros de rede/Timeout: %d\n", count)
		} else {
			fmt.Printf("- Status HTTP %d:         %d\n", status, count)
		}
	}
	fmt.Println("========================================")
}
