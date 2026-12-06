package main
import "fmt"

type Identitas struct {
	Nama string
	Umur int
}

type Pendidikan struct {
	Jurusan string
	Sekolah string
}

type Taruna struct {
	Identitas  Identitas
	Pendidikan Pendidikan
	Tingkat    int
}

func main() {
	taruna := Taruna{
		Identitas: Identitas{
			Nama: "Azizah Nur Rohmah",
			Umur: 18,
		},
		Pendidikan: Pendidikan{
			Jurusan: "Rekayasa Perangkat Lunak",
			Sekolah: "SMKN 2 Subang",
		},
		Tingkat: 3,
	}

	fmt.Println("Data Lengkap Taruna")
	fmt.Println("Nama:", taruna.Identitas.Nama)
	fmt.Println("Umur:", taruna.Identitas.Umur)
	fmt.Println("Sekolah:", taruna.Pendidikan.Sekolah)
	fmt.Println("Jurusan:", taruna.Pendidikan.Jurusan)
	fmt.Println("Tingkat:", taruna.Tingkat)
}