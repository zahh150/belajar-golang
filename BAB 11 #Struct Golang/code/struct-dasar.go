package main
import "fmt"

type Taruna struct {
	Nama    string
	Umur    int
	Jurusan string
	Tingkat int
	Aktif bool
}

func main() {
	taruna := Taruna{
		Nama:    "Azizah Nur Rohmah",
		Umur:    18,
		Jurusan: "Rekayasa Perangkat Lunak",
		Tingkat: 3,
		Aktif: true,
	}

	fmt.Println("Data Taruna")
	fmt.Println("Nama:", taruna.Nama)
	fmt.Println("Umur:", taruna.Umur)
	fmt.Println("Jurusan:", taruna.Jurusan)
	fmt.Println("Tingkat:", taruna.Tingkat)
	fmt.Println("Aktif:", taruna.Aktif)
}