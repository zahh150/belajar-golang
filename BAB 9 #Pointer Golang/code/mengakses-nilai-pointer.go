package main
import "fmt"

func main() {
	angka := 100
	ptr := &angka

	fmt.Println("Nilai pointer:", *ptr)
}