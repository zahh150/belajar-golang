package main
import "fmt"

type Tanaman struct {
	Nama           string
	Tinggi         int
	Pertumbuhan    int
}

func (t Tanaman) TinggiSetelahSebulan() int {
	return t.Tinggi + t.Pertumbuhan
}

func main() {
	sayuran := Tanaman{
		Nama:        "Kangkung",
		Tinggi:      01,
		Pertumbuhan: 3,
	}

	hasil := sayuran.TinggiSetelahSebulan()

	fmt.Println("Nama tanaman:", sayuran.Nama)
	fmt.Println("Tinggi sekarang:", sayuran.Tinggi, "cm")
	fmt.Println("Pertumbuhan per bulan:", sayuran.Pertumbuhan, "cm")
	fmt.Println("Tinggi setelah sebulan:", hasil, "cm")
}