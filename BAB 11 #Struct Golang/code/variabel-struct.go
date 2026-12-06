package main
import "fmt"

type Latgab struct {
	Nama       string
	Durasi     int
	Lokasi     string
	Peserta    int
}

func main() {
	var pelatihan Latgab

	pelatihan.Nama = "Latihan Gabungan"
	pelatihan.Durasi = 2
	pelatihan.Lokasi = "Lapangan Utama"
	pelatihan.Peserta = 1000

	fmt.Println("Informasi Latgab")
	fmt.Println("Nama:", pelatihan.Nama)
	fmt.Println("Durasi:", pelatihan.Durasi, "hari")
	fmt.Println("Lokasi:", pelatihan.Lokasi)
	fmt.Println("Jumlah Peserta:", pelatihan.Peserta)
}