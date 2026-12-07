package main
import "fmt"

func ubah(x *int) {
    *x = 250
}

func main() {
    angka := 200
    ubah(&angka)

    fmt.Println("Nilai setelah diubah:", angka)
}