package main
import "fmt"

type Perumahan struct {
	Unit string
	Warna string
}

func (k Perumahan) UbahWarna(warnaBaru string) {
	k.Warna = warnaBaru

	fmt.Println("Warna di dalam method:", k.Warna)
}

func main() {
	rumah := Perumahan{
		Unit: "A01",
		Warna: "Cokelat",
	}

	fmt.Println("Sebelum method dipanggil:", rumah.Warna)

	rumah.UbahWarna("Biru")

	fmt.Println("Setelah method dipanggil:", rumah.Warna)
}