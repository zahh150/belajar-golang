package main

import "fmt"

func ubah(nilai int) {
    nilai = 100
    fmt.Println("Nilai dalam fungsi:", nilai)
}

func main() {
    angka := 20

    ubah(angka)

    fmt.Println("Nilai di luar fungsi:", angka)
}