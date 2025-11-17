# Web Scraping dengan Goroutine

Proyek ini adalah contoh sederhana yang menunjukkan bagaimana melakukan _web scraping_ pada beberapa URL secara bersamaan di Go menggunakan Goroutine dan `sync.WaitGroup` untuk meningkatkan efisiensi.

## Deskripsi

Secara tradisional, melakukan scraping pada beberapa URL akan dilakukan secara sekuensial (satu per satu). Proses ini bisa memakan banyak waktu, terutama jika jumlah URL banyak atau koneksi lambat.

Program ini mendemonstrasikan pendekatan konkuren, di mana setiap URL di-scrape dalam _goroutine_-nya sendiri. `sync.WaitGroup` digunakan untuk memastikan program utama menunggu semua proses scraping selesai sebelum keluar. Hasilnya, total waktu yang dibutuhkan jauh lebih singkat dibandingkan dengan pendekatan sekuensial.

## Cara Kerja

1.  **Daftar URL**: Program ini memiliki daftar URL yang akan di-scrape.
2.  **Inisialisasi WaitGroup**: Sebuah `sync.WaitGroup` diinisialisasi untuk melacak jumlah goroutine yang aktif.
3.  **Menjalankan Goroutine**: Untuk setiap URL dalam daftar, program menjalankan fungsi `scrapeURL` sebagai _goroutine_ baru. `WaitGroup` diinkrementasi (`wg.Add(1)`) untuk setiap goroutine yang dimulai.
4.  **Proses Scraping**: Fungsi `scrapeURL` mengirimkan permintaan HTTP GET ke URL, mencatat waktu yang dibutuhkan, dan mencetak status respons. Setelah selesai, ia memanggil `wg.Done()` untuk menandakan bahwa goroutine tersebut telah menyelesaikan tugasnya.
5.  **Menunggu Selesai**: Program utama memanggil `wg.Wait()`, yang akan memblokir eksekusi hingga semua goroutine yang dilacak oleh `WaitGroup` selesai (yaitu, sampai `wg.Done()` telah dipanggil untuk setiap `wg.Add(1)`).
6.  **Hasil Akhir**: Setelah semua proses scraping selesai, program mencetak total waktu yang dibutuhkan.

## Cara Menjalankan

Untuk menjalankan program ini, pastikan Anda memiliki Go yang terinstal di sistem Anda.

1.  Buka terminal atau command prompt.
2.  Arahkan ke direktori proyek:
3.  Jalankan file `main.go`:
    ```bash
    go run main.go
    ```

## Contoh Output

Anda akan melihat output yang mirip dengan di bawah ini. Urutan URL yang selesai mungkin berbeda setiap kali dijalankan karena sifat konkuren dari program.

```
Memulai web scraping pada 10 URL...
Selesai scrape https://www.wikipedia.org dengan status 200 OK dalam 502.1ms
Selesai scrape https://www.google.com dengan status 200 OK dalam 550.7ms
Selesai scrape https://www.medium.com dengan status 200 OK dalam 1.2s
Selesai scrape https://www.stackoverflow.com dengan status 200 OK dalam 1.5s
Selesai scrape https://www.github.com dengan status 200 OK dalam 1.8s
Selesai scrape https://www.reddit.com dengan status 200 OK dalam 2.1s
Selesai scrape https://www.twitter.com dengan status 200 OK dalam 2.5s
Selesai scrape https://www.linkedin.com dengan status 200 OK dalam 2.8s
Selesai scrape https://www.instagram.com dengan status 200 OK dalam 3.1s
Selesai scrape https://www.facebook.com dengan status 200 OK dalam 3.4s
Selesai semua web scraping dalam 3.4s
```

Perhatikan bagaimana total waktu eksekusi (sekitar 3-5 detik) jauh lebih singkat daripada jika setiap permintaan dijalankan secara sekuensial (yang bisa memakan waktu hingga 30 detik atau lebih).
