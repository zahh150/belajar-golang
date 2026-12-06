
package main

import "fmt"

func main() {
    nilai := 90

    if nilai >= 95 {
        fmt.Println("Nilai A")
    } else if nilai >= 85 {
        fmt.Println("Nilai B")
    } else {
        fmt.Println("Nilai C atau di bawahnya")
    }
}
