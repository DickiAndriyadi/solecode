package main

import (
	"fmt"
	"sync"
)

func main() {
	// dikarenakan diminta untuk membuat data slice integer yang besar
	// maka saya mencoba membuat sebuah list data yang berisi angka 1 sampai 1.000.000
	numbers := make([]int, 1_000_000)
	for i := range numbers {
		numbers[i] = i + 1
	}

	// jalankan proses hitung dengan 4 worker sesuai dengan permintaan / bisa di ganti jumlah workernya sesuai kebutuhan
	result := sumEvenConcurrent(numbers, 4)

	fmt.Printf("Total penjumlahan seluruh angka genap: %d\n", result)
}

func sumEvenConcurrent(nums []int, workers int) int {
	// disini fungsinya untuk menghitung berapa banyak angka yang diproses tiap worker
	// misalnya: 1.000.000 angka dibagi 4 worker = 250.000 per worker
	chunkSize := len(nums) / workers

	// disini fungsinya channel untuk mengumpulkan hasil dari tiap worker
	// saya menggunakan buffered channel dengan kapasitas = jumlah worker (agar tidak blocking / worker tidak perlu menunggu saat mengirim hasil)
	resultChan := make(chan int, workers)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		// ini untuk menentukan batas awal dan akhir angka yang diambil worker di looping saat ini
		// semisalkan looping ke-0: start=0, end=249.999
		// lalu looping ke-1: start=250.000, end=499.999
		// dan seterus nya
		start := i * chunkSize
		end := start + chunkSize

		// khusus untuk worker terakhir ambil semua sisa datanya. contohnya disini akan mendapatkan angka 1.000.000 (len(nums)=1.000.000)
		// ini untuk mengantisipasi jika data tidak habis ketika sudah dibagi rata
		if i == workers-1 {
			end = len(nums)
		}

		// declare variable untuk mengambil potongan slice nya
		chunk := nums[start:end]

		go func(c []int) {
			defer wg.Done()

			// declare variable sum untuk menyimpan hasil penjumlahan angka genap di potongan slice ini
			sum := 0
			for _, n := range c {
				if n%2 == 0 {
					sum += n
				}
			}

			// kirim hasil penjumlahan ke channel
			resultChan <- sum
		}(chunk)
	}

	// jalankan goroutine terpisah untuk menunggu semua worker selesai,
	// agar tidak terjadi deadlock karena saling tunggu saat membaca dari channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// declare variable total untuk menyimpan hasil penjumlahan akhir
	total := 0
	for partialSum := range resultChan {
		total += partialSum
	}

	return total
}
