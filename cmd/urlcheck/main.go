package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

type result struct {
	URL      string
	Status   int
	Err      error
	TimedOut bool
	Duration time.Duration
}

func (r result) String() string {
	switch {
	case r.TimedOut:
		return fmt.Sprintf("TIMEOUT  %s", r.URL)
	case r.Err != nil:
		return fmt.Sprintf("ERROR    %s  %v", r.URL, r.Err)
	default:
		return fmt.Sprintf("%-8d %s  (%v)", r.Status, r.URL, r.Duration.Round(time.Millisecond))
	}
}

func main() {
	file := flag.String("file", "cmd/urlcheck/urls.txt", "file with one URL per line")
	workers := flag.Int("workers", 5, "number of concurrent workers (1 = one by one)")
	timeout := flag.Duration("timeout", 30*time.Second, "time limit for the whole run")
	flag.Parse()

	if *workers < 1 {
		fmt.Fprintln(os.Stderr, "error: -workers must be at least 1")
		os.Exit(1)
	}

	urls, err := readURLs(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if len(urls) == 0 {
		fmt.Fprintf(os.Stderr, "error: no URLs found in %s\n", *file)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	fmt.Printf("Checking %d URLs with %d worker(s), timeout %v\n\n", len(urls), *workers, *timeout)

	start := time.Now()
	var results []result
	for r := range checkAll(ctx, urls, *workers) {
		fmt.Println(r)
		results = append(results, r)
	}
	elapsed := time.Since(start)

	printSummary(results, elapsed)
}

func readURLs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return urls, nil
}

func checkAll(ctx context.Context, urls []string, workers int) <-chan result {
	jobs := make(chan string)
	results := make(chan result)
	client := &http.Client{}

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range jobs {
				results <- check(ctx, client, url)
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, url := range urls {
			jobs <- url
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func check(ctx context.Context, client *http.Client, url string) result {
	start := time.Now()
	r := result{URL: url}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		r.Err = err
		return r
	}
	req.Header.Set("User-Agent", "go-basics-urlcheck/1.0")

	resp, err := client.Do(req)
	r.Duration = time.Since(start)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
			r.TimedOut = true
		} else {
			r.Err = err
		}
		return r
	}
	resp.Body.Close()

	r.Status = resp.StatusCode
	return r
}

func printSummary(results []result, elapsed time.Duration) {
	slices.SortFunc(results, func(a, b result) int {
		return strings.Compare(a.URL, b.URL)
	})

	var ok, failed, timedOut int
	fmt.Println()
	fmt.Println("Summary (sorted by URL):")
	for _, r := range results {
		fmt.Println("  " + r.String())
		switch {
		case r.TimedOut:
			timedOut++
		case r.Err != nil:
			failed++
		default:
			ok++
		}
	}

	fmt.Printf("\n%d checked: %d responded, %d errors, %d timed out in %v\n",
		len(results), ok, failed, timedOut, elapsed.Round(time.Millisecond))
}
