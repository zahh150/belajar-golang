package main
import "fmt"

func main() {
	tinggi := 6

	for i := 1; i <= tinggi; i++ {
		for j := 1; j <= (2*tinggi - 1); j++ {
			switch {
			case j >= tinggi-(i-1) && j <= tinggi+(i-1):
				fmt.Print("*")
			default:
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
	for {
		fmt.Println("Looping terus")
		break
	}
}