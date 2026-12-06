package main
import "fmt"

func luasPersegi(panjang, lebar int) (luas int) {
    luas = panjang * lebar
    return
}

func main() {
    fmt.Println("Luas:", luasPersegi(10, 8))
}