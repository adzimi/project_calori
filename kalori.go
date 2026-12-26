package main

import "fmt"

func main() {
	var n, minimalkalori, usia int
	var nama string
	var sisa, kalorikurang float64
	var kalori, berat float64
	var pilihan string
	var valid bool

	for i := 1; i <= 5; i++ {

		valid = true
		kalori = 0
		sisa = 0
		kalorikurang = 0

		fmt.Printf("\nPerhitungan ke-%d dari 5\n", i)

		fmt.Println("================================================")
		fmt.Println("              PROGRAM KALORI PELARI")
		fmt.Println("================================================")

		fmt.Print("Masukkan nama pelari: ")
		fmt.Scan(&nama)

		fmt.Print("Masukkan usia: ")
		fmt.Scan(&usia)

		if usia <= 0 || usia > 100 {
			fmt.Println("Usia tidak valid")
			valid = false
		}

		if valid {
			fmt.Print("Masukkan berat badan (kg): ")
			fmt.Scan(&berat)

			if berat < 40 || berat > 200 {
				fmt.Println("Berat badan tidak valid")
				valid = false
			}
		}

		if valid {
			fmt.Print("Masukkan jumlah kilometer: ")
			fmt.Scan(&n)

			if n <= 0 {
				fmt.Println("Jumlah kilometer tidak valid")
				valid = false
			}
		}

		if valid {
			fmt.Print("Masukkan target kalori: ")
			fmt.Scan(&minimalkalori)

			if minimalkalori <= 0 {
				fmt.Println("Target kalori tidak valid")
				valid = false
			}
		}

		if valid {

			if berat >= 90 {
				for j := 1; j <= n; j++ {
					kalori += berat * 1.036
				}

			} else if berat >= 40 && berat <= 89 {
				for j := 1; j <= n; j++ {
					kalori += berat * 0.99
				}
			}

			if kalori < float64(minimalkalori) {
				kalorikurang = float64(minimalkalori) - kalori
			} else if kalori > float64(minimalkalori) {
				sisa = kalori - float64(minimalkalori)
			}

			// OUTPUT LAPORAN
			fmt.Println("\n================================================")
			fmt.Println("              LAPORAN KALORI PELARI")
			fmt.Println("================================================")

			fmt.Println("Nama Pelari             :", nama)
			fmt.Println("Usia                    :", usia)
			fmt.Println("Berat                   :", berat)
			fmt.Printf("Kalori yang dihasilkan  : %.2f\n", kalori)
			fmt.Println("Target kalori           :", minimalkalori)

			if kalori >= float64(minimalkalori) {
				fmt.Println("Kalori harian mencukupi")
				fmt.Printf("Kalori melebihi target  : %.2f\n", sisa)
			} else {
				fmt.Printf("Sisa kalori dibutuhkan  : %.2f\n", kalorikurang)
				fmt.Println("Target kalori harian belum mencukupi")
			}

			fmt.Println("================================================")
		}

		if i < 5 {

			for {
				fmt.Print("\nApakah ingin menghitung kembali? (ya/tidak): ")
				fmt.Scan(&pilihan)

				if pilihan == "ya" {
					break
				} else if pilihan == "tidak" {
					fmt.Println("Terima kasih telah menggunakan program!")
					return
				} else {
					fmt.Println("Pilihan tidak valid. Masukkan ya atau tidak.")
				}
			}

		} else {
			fmt.Println("\nBatas maksimal 5 kali perhitungan telah tercapai.")
			fmt.Println("Terima kasih telah menggunakan program!")
		}
	}
}
