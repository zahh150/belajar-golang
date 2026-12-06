package main
import "fmt"

func TampilkanData(data interface{}) {
	fmt.Println("Data:", data)
}

func main() {
	TampilkanData("Belajar Golang")
	TampilkanData(2026)
	TampilkanData(85.5)
	TampilkanData(true)

	fmt.Println("\nMenggunakan Type Assertion:")

	var nilai interface{} = "SantriKoding"

	teks, ok := nilai.(string)

	if ok {
		fmt.Println("Nilai string:", teks)
	}

	fmt.Println("\nMenggunakan Type Switch:")

	var informasi interface{} = 150

	switch v := informasi.(type) {
	case string:
		fmt.Println("Tipe data String:", v)
	case int:
		fmt.Println("Tipe data Integer:", v)
	case float64:
		fmt.Println("Tipe data Float:", v)
	case bool:
		fmt.Println("Tipe data Boolean:", v)
	default:
		fmt.Println("Tipe data tidak dikenal")
	}
}