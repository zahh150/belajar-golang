package main
import "fmt"

type Taruna struct {
	Nama   string
	Tingkat int
}

func naikTingkat(taruna *Taruna) {
	taruna.Tingkat++
}

func main() {
	taruna := Taruna{
		Nama: "Azizah Nur Rohmah",
		Tingkat: 1,
	}

	fmt.Println("Sebelum Kenaikan Tingkat")
	fmt.Println("Nama:", taruna.Nama)
	fmt.Println("Tingkat:", taruna.Tingkat)

	naikTingkat(&taruna)

	fmt.Println()
	fmt.Println("Setelah Kenaikan Tingkat")
	fmt.Println("Nama:", taruna.Nama)
	fmt.Println("Tingkat:", taruna.Tingkat)
}