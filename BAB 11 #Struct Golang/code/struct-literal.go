package main
import "fmt"

type Perlengkapan struct {
	Nama  string
	Jumlah int
	Kondisi string
}

func main() {
	sepatu := Perlengkapan{
		Nama:    "Sepatu PDL",
		Jumlah:  1,
		Kondisi: "Baik",
	}

	seragam := Perlengkapan{
		Nama:    "Seragam PDL",
		Jumlah:  2,
		Kondisi: "Baik",
	}

	fmt.Println("Data Perlengkapan Taruna")
	fmt.Println("------------------------")
	fmt.Println("Nama:", sepatu.Nama)
	fmt.Println("Jumlah:", sepatu.Jumlah)
	fmt.Println("Kondisi:", sepatu.Kondisi)

	fmt.Println()

	fmt.Println("Nama:", seragam.Nama)
	fmt.Println("Jumlah:", seragam.Jumlah)
	fmt.Println("Kondisi:", seragam.Kondisi)
}