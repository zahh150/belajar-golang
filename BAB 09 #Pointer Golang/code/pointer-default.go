package main
import "fmt"

func main(){
	angka := new(int)
	*angka = 85

	fmt.Println("Nilai:", *angka)
}