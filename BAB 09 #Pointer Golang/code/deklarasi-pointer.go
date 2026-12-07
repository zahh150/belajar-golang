package main
import "fmt"

func main() {
	var angka int = 100
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
}