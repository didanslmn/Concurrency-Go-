package main

// membuat program yang mencari bilangan prima secara concurrent menggunakan goroutine dan channel
import (
	"fmt"
	"math"
	"sync"
)

// fungsi untuk memeriksa apakah sebuah bilangan adalah prima
func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	sqrtN := int(math.Sqrt(float64(n)))
	for i := 2; i <= sqrtN; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// fungsi untuk mencari bilangan prima dalam rentang tertentu
func findPrimes(start, end int, ch chan<- []int, wg *sync.WaitGroup) {
	defer wg.Done()
	var primes []int
	for i := start; i <= end; i++ {
		if isPrime(i) {
			primes = append(primes, i)
		}
	}
	ch <- primes
}
func main() {
	var wg sync.WaitGroup
	ch := make(chan []int, 4) // buffered channel untuk menampung hasil dari 4 goroutine
	ranges := [][2]int{{1, 25}, {26, 50}, {51, 75}, {76, 100}}

	// menjalankan goroutine untuk setiap rentang bilangan
	for _, r := range ranges {
		wg.Add(1)
		go findPrimes(r[0], r[1], ch, &wg)
	}
	// menutup channel setelah semua goroutine selesai
	go func() {
		wg.Wait()
		close(ch)
	}()
	// menerima hasil dari channel dan mencetaknya
	for primes := range ch {
		fmt.Println(primes)
	}
}
