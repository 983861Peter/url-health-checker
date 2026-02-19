package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// URLStatus represents the result of checking a URL
type URLStatus struct {
    URL          string
    StatusCode   int
    ResponseTime time.Duration
    Error        error
}

func main() {
    fmt.Println("🔍 URL Health Checker")
    fmt.Println("=====================")
    fmt.Println("A tool to check if websites are online")
    fmt.Println()

    // Read URLs from file
    urls, err := readURLsFromFile("urls.txt")
    if err != nil {
        fmt.Printf("❌ Error reading URLs: %v\n", err)
        fmt.Println("Creating a sample urls.txt file for you...")
        createSampleURLsFile()
        urls, _ = readURLsFromFile("urls.txt")
    }

    fmt.Printf("📋 Found %d URLs to check\n\n", len(urls))

    // Check each URL concurrently
    results := make(chan URLStatus, len(urls))
    // Semaphore to limit concurrency to 10 requests at a time
    sem := make(chan struct{}, 10)
    
    for _, url := range urls {
        go func(u string) {
            sem <- struct{}{} // Acquire token
            checkURL(u, results)
            <-sem // Release token
        }(url)
    }

    // Collect and display results
    for i := 0; i < len(urls); i++ {
        result := <-results
        displayResult(result)
    }

    fmt.Println("\n✅ Health check complete!")
}

// readURLsFromFile reads URLs from a text file
func readURLsFromFile(filename string) ([]string, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, fmt.Errorf("could not open file: %v", err)
    }
    defer file.Close() // Ensure file is closed when function returns

    var urls []string
    scanner := bufio.NewScanner(file)
    
    for scanner.Scan() {
        url := strings.TrimSpace(scanner.Text())
        if url != "" && !strings.HasPrefix(url, "#") { // Skip empty lines and comments
            // Add https:// prefix if missing
            if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
                url = "https://" + url
            }
            urls = append(urls, url)
        }
    }

    if err := scanner.Err(); err != nil {
        return nil, fmt.Errorf("error reading file: %v", err)
    }

    return urls, nil
}

// checkURL performs the HTTP request and measures response time
func checkURL(url string, results chan<- URLStatus) {
    start := time.Now()
    
    // Create HTTP client with timeout
    client := http.Client{
        Timeout: 10 * time.Second,
    }

    // Create request with custom User-Agent to avoid being blocked
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        results <- URLStatus{URL: url, Error: err}
        return
    }
    req.Header.Set("User-Agent", "URLHealthChecker/1.0")

    // Make the request
    resp, err := client.Do(req)
    
    responseTime := time.Since(start)
    
    if err != nil {
        results <- URLStatus{
            URL:     url,
            Error:   err,
        }
        return
    }
    defer resp.Body.Close()

    results <- URLStatus{
        URL:          url,
        StatusCode:   resp.StatusCode,
        ResponseTime: responseTime,
    }
}

// displayResult prints the result in a formatted way
func displayResult(result URLStatus) {
    if result.Error != nil {
        fmt.Printf("❌ %s - Error: %v\n", result.URL, result.Error)
        return
    }

    // Choose emoji based on status code
    statusEmoji := "✅" // Good (2xx)
    if result.StatusCode >= 300 && result.StatusCode < 400 {
        statusEmoji = "↪️" // Redirect
    } else if result.StatusCode >= 400 && result.StatusCode < 500 {
        statusEmoji = "⚠️" // Client error
    } else if result.StatusCode >= 500 {
        statusEmoji = "🔥" // Server error
    }

    fmt.Printf("%s %s - Status: %d (%.2fs)\n", 
        statusEmoji, 
        result.URL, 
        result.StatusCode, 
        result.ResponseTime.Seconds())
}

// createSampleURLsFile creates a sample urls.txt file if it doesn't exist
func createSampleURLsFile() {
    sampleURLs := `# Add URLs to check (one per line)
# Lines starting with # are comments
google.com
github.com
stackoverflow.com
https://httpbin.org/status/404
https://httpbin.org/status/500
https://nonexistent-website-12345.com`

    err := os.WriteFile("urls.txt", []byte(sampleURLs), 0644)
    if err != nil {
        fmt.Printf("Error creating sample file: %v\n", err)
    } else {
        fmt.Println("✅ Created sample urls.txt file")
    }
}