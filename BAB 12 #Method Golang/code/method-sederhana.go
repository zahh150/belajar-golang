package main
import "fmt"

type Harimau struct {
	Nama  string
	Warna string
	Umur  int
}

func (h Harimau) Perkenalan() {
	fmt.Printf("Halo, nama Harimau ini %s.\n", h.Nama)
	fmt.Printf("Warnanya %s dan berumur %d tahun.\n", h.Warna, h.Umur)
}

func main() {
	hewan := Harimau{
		Nama:  "Xander",
		Warna: "Putih Hitam",
		Umur:  5,
	}
	hewan.Perkenalan()
}