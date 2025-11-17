package main

/* Real Case: Web Scraping dengan Goroutine dan WaitGroup
    Misalkan kita ingin melakukan web scraping pada beberapa URL secara bersamaan.
    Dengan menggunakan goroutine dan waitgroup, kita dapat mempercepat proses ini.
	Scraping 10 URL sekuensial memakan waktu 30 detik. Dengan goroutine cukup 3 detik!*/

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// fungsi untuk melakukan web scraping pada sebuah URL

func scrapeURL(url string, wg *sync.WaitGroup) {
	defer wg.Done() // menandakan goroutine sudah selesai

	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Gagal mengambil %s: %v\n", url, err)
		return
	}
	defer resp.Body.Close()
	duration := time.Since(start)
	fmt.Printf("Selesai scrape %s dengan status %s dalam %v\n", url, resp.Status, duration)
}

func main() {
	urls := []string{
		"https://www.google.com",
		"https://www.github.com",
		"https://www.stackoverflow.com",
		"https://www.reddit.com",
		"https://www.medium.com",
		"https://www.wikipedia.org",
		"https://www.twitter.com",
		"https://www.facebook.com",
		"https://www.linkedin.com",
		"https://www.instagram.com",
	}

	var wg sync.WaitGroup

	fmt.Printf("Memulai web scraping pada %d URL...\n", len(urls))
	startTime := time.Now()

	// menjalankan goroutine untuk setiap URL
	for _, url := range urls {
		wg.Add(1)
		go scrapeURL(url, &wg) // menjalankan goroutine untuk setiap URL, kirim pointer ke waitgroup
	}

	wg.Wait() // menunggu semua goroutine selesai
	totalTime := time.Since(startTime)
	fmt.Printf("Selesai semua web scraping dalam %v\n", totalTime) // ~3-5 detik, bukan 30 detik

}
