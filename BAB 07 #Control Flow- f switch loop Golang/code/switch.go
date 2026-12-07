package main
import "fmt"

func main() {
	hari := "Sabtu"

switch hari {
case "Sabtu":
    fmt.Println("Awal minggu")
case "Kamis", "Minggu":
    fmt.Println("Weekend!")
default:
    fmt.Println("Hari biasa")
}

}