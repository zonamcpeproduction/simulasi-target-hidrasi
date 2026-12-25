package main

import "fmt"

type SesiHidrasi struct {
	Nama       string
	TargetMl   float64
	AwalMl     float64
	TotalMl    float64
	TotalCatat int
	TotalKorek int
}

func bacaBaris() string {
	var hasil string
	var ch byte
	for {
		n, err := fmt.Scanf("%c", &ch)
		if err != nil || n == 0 || ch == '\n' {
			break
		}
		if ch != '\r' {
			hasil += string(ch)
		}
	}
	return hasil
}

func mintaNama() string {
	fmt.Print("Masukkan nama pengguna: ")
	nama := bacaBaris()
	if nama == "" {
		return "Pengguna"
	}
	return nama
}

func mintaAngka(pesan string, batasBawah float64, batasAtas float64, bolehSamaBawah bool) float64 {
	for {
		fmt.Print(pesan)
		teks := bacaBaris()

		var nilai float64
		var sisa byte
		n, _ := fmt.Sscanf(teks, "%f%c", &nilai, &sisa)
		if n != 1 {
			fmt.Println("Error: masukkan angka yang valid.")
			continue
		}

		validBawah := nilai > batasBawah
		if bolehSamaBawah {
			validBawah = nilai >= batasBawah
		}
		if !validBawah || nilai > batasAtas {
			fmt.Printf("Error: angka harus di rentang %.0f sampai %.0f.\n", batasBawah, batasAtas)
			continue
		}
		return nilai
	}
}

func mintaKonfirmasi(pesan string) bool {
	for {
		fmt.Print(pesan)
		jawab := bacaBaris()
		if jawab == "y" || jawab == "Y" {
			return true
		} else if jawab == "n" || jawab == "N" {
			return false
		} else {
			fmt.Println("Error: balas dengan y atau n.")
		}
	}
}

func (s *SesiHidrasi) catatMinum() {
	jumlah := mintaAngka("Jumlah minum (1 - 5000 ml): ", 0, 5000, false)
	s.TotalMl += jumlah
	s.TotalCatat++
	fmt.Printf("Tercatat! Total air sekarang: %.0f ml\n", s.TotalMl)
}

func (s *SesiHidrasi) koreksiMinum() {
	if s.TotalMl == 0 {
		fmt.Println("Error: total masih 0 ml, belum ada yang bisa dikoreksi.")
		return
	}

	for {
		jumlah := mintaAngka("Jumlah koreksi (1 - 5000 ml): ", 0, 5000, false)
		if jumlah > s.TotalMl {
			fmt.Printf("Error: koreksi melebihi total saat ini (%.0f ml).\n", s.TotalMl)
			continue
		}
		s.TotalMl -= jumlah
		s.TotalKorek++
		fmt.Printf("Koreksi tersimpan! Total air sekarang: %.0f ml\n", s.TotalMl)
		return
	}
}

func (s SesiHidrasi) hitungPersen() float64 {
	if s.TargetMl == 0 {
		return 0
	}
	return (s.TotalMl / s.TargetMl) * 100
}

func (s SesiHidrasi) tampilStatus() {
	persen := s.hitungPersen()

	fmt.Printf("\n%s | %.0f / %.0f ml (%.1f%%)\n", s.Nama, s.TotalMl, s.TargetMl, persen)
	fmt.Print("Progress: [")
	for langkah := 1; langkah <= 10; langkah++ {
		if float64(langkah*10) <= persen {
			fmt.Print("#")
		} else {
			fmt.Print("-")
		}
	}
	fmt.Println("]")

	if s.TotalMl > s.TargetMl {
		fmt.Printf("Status: Target tercapai (kelebihan %.0f ml)\n", s.TotalMl-s.TargetMl)
	} else if s.TotalMl == s.TargetMl {
		fmt.Println("Status: Target tercapai pas")
	} else if persen >= 50 {
		fmt.Printf("Status: Hampir tercapai (kurang %.0f ml)\n", s.TargetMl-s.TotalMl)
	} else {
		fmt.Printf("Status: Masih kurang (kurang %.0f ml)\n", s.TargetMl-s.TotalMl)
	}
}

func (s SesiHidrasi) tampilRingkasan() {
	persen := s.hitungPersen()
	fmt.Println("\n=== RINGKASAN AKHIR ===")
	fmt.Printf("Pengguna : %s\n", s.Nama)
	fmt.Printf("Air awal : %.0f ml\n", s.AwalMl)
	fmt.Printf("Air akhir: %.0f ml\n", s.TotalMl)
	fmt.Printf("Target   : %.0f ml (%.1f%%)\n", s.TargetMl, persen)
	fmt.Printf("Aktivitas: %d catat, %d koreksi\n", s.TotalCatat, s.TotalKorek)

	if s.TotalMl >= s.TargetMl {
		fmt.Println("Hasil    : Target harian tercapai.")
	} else {
		fmt.Printf("Hasil    : Belum tercapai, kurang %.0f ml.\n", s.TargetMl-s.TotalMl)
	}
}

func main() {
	fmt.Println("=== SIMULASI TARGET HIDRASI HARIAN ===")

	sesi := SesiHidrasi{
		Nama: mintaNama(),
	}
	sesi.TargetMl = mintaAngka("Target minum harian (1 - 10000 ml): ", 0, 10000, false)
	sesi.AwalMl = mintaAngka("Asupan air awal (0 - 10000 ml): ", 0, 10000, true)
	sesi.TotalMl = sesi.AwalMl

	jalan := true
	for jalan {
		fmt.Println("\nMenu:")
		fmt.Println("1. Catat minum")
		fmt.Println("2. Koreksi minum")
		fmt.Println("3. Lihat status")
		fmt.Print("Pilih (1/2/3): ")

		pilihan := bacaBaris()
		if pilihan == "1" {
			sesi.catatMinum()
		} else if pilihan == "2" {
			sesi.koreksiMinum()
		} else if pilihan == "3" {
			sesi.tampilStatus()
		} else {
			fmt.Println("Error: pilihan harus 1, 2, atau 3.")
		}

		jalan = mintaKonfirmasi("Lanjut ke menu berikutnya? (y/n): ")
	}
9
	sesi.tampilRingkasan()
}
