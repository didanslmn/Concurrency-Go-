package main

import (
	"fmt"
	"sync" //-----> import waitgroup dari package sync
	"time"
)

func pasangPondasi(wg *sync.WaitGroup) {
	defer wg.Done() // <---- menandakan bahwa goroutine ini sudah selesai

	fmt.Println("pekerja 1: Memasang pondasi...")
	time.Sleep(3 * time.Second) //-----> simulasi proses yang memakan waktu 3 detik
	fmt.Println("Pondasi selesai dipasang.")
}

func pasangTembok(wg *sync.WaitGroup) {
	defer wg.Done() // <---- menandakan bahwa goroutine ini sudah selesai

	fmt.Println("pekerja 2: Memasang tembok...")
	time.Sleep(2 * time.Second) //-----> simulasi proses yang memakan waktu 2 detik
	fmt.Println("Tembok selesai dipasang.")
}

func pasangAtap(wg *sync.WaitGroup) {
	defer wg.Done() // <---- menandakan bahwa goroutine ini sudah selesai

	fmt.Println("pekerja 3:Memasang atap...")
	time.Sleep(1 * time.Second) //-----> simulasi proses yang memakan waktu 1 detik
	fmt.Println("Atap selesai dipasang.")
}

func main() {
	fmt.Println("supervisor: Memulai pembangunan rumah...")

	var wg sync.WaitGroup //-----> inisialisasi waitgroup

	// tambahkan 3 pekerja ke hitungan
	wg.Add(3) // <---- menambah counter waitgroup sebelum menjalankan goroutine (3 pekerja)

	go pasangPondasi(&wg) //-----> menjalankan goroutine untuk memasang pondasi
	go pasangTembok(&wg)  //-----> menjalankan goroutine untuk memasang tembok
	go pasangAtap(&wg)    //-----> menjalankan goroutine untuk memasang atap

	fmt.Println("supervisor: Menunggu semua pekerja selesai...")
	wg.Wait() //-----> menunggu semua goroutine selesai
	fmt.Println("supervisor: Pembangunan rumah selesai!")
}
