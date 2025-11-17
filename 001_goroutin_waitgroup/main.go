package main

import (
	"fmt"
	"sync" //-----> import waitgroup dari package sync
	"time"
)

func hitungTambah(nama string, wg *sync.WaitGroup) {
	defer wg.Done() //-----> menandakan bahwa goroutine ini sudah selesai

	for i := 1; i <= 3; i++ {
		fmt.Printf("%s: %d\n", nama, i)
		time.Sleep(time.Second) //-----> simulasi proses yang memakan waktu 1 detik
	}
}
func main() {
	var wg sync.WaitGroup //-----> inisialisasi waitgroup

	// jalankan 3 goroutine
	for i := 0; i < 3; i++ {
		wg.Add(1) //-----> menambah counter waitgroup sebelum menjalankan goroutine
		go hitungTambah(fmt.Sprintf("Goroutine %d", i+1), &wg)
	}

	wg.Wait() //-----> menunggu semua goroutine selesai
	fmt.Println("Semua goroutine selesai")
}
