package main
import "fmt"

func tambah(a, b int) int {
    return a + b
}

func main() {
    hasil := tambah(10, 5)
    fmt.Println("Hasil:", hasil)
}