package main

import (
	"fmt"
	"time"
)

func kirimData(ch chan string, pesan string) {
	time.Sleep(2 * time.Second)
	ch <- pesan // mengirim data ke channel
}

func main() {
	// buffered channel
	ch := make(chan string, 2) // membuat buffered channel dengan kapasitas 2

	ch <- "Pesan 1" // mengirim data ke channel
	ch <- "Pesan 2" // mengirim data ke channel

	fmt.Println(<-ch) // menerima data dari channel
	fmt.Println(<-ch) // menerima data dari channel

	// unbuffered chanel dengan goroutine
	pesan := make(chan string)
	go kirimData(pesan, "Halo dari goroutine!")

	msg := <-pesan // menerima data dari channel
	fmt.Println(msg)

	// select statement
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "Data dari channel 1"
	}()
	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "Data dari channel 2"
	}()

	// menerima data yang pertama selesai dari kedua channel menggunakan select
	select {
	case msg1 := <-ch1:
		fmt.Println(msg1)
	case msg2 := <-ch2:
		fmt.Println(msg2)
	case <-time.After(3 * time.Second):
		fmt.Println("Timeout menunggu data")
	}
}
