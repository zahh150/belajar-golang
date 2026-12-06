package main

import "fmt"

type AlatElektronik interface {
	Operasikan()
}

type Televisi struct {
	Merek string
}

type KipasAngin struct {
	Kecepatan int
}

func (t Televisi) Operasikan() {
	fmt.Println("Menyalakan televisi merek", t.Merek)
}

func (k KipasAngin) Operasikan() {
	fmt.Println("Menyalakan kipas angin dengan kecepatan", k.Kecepatan)
}

func TampilkanElektronik(alat AlatElektronik) {
	alat.Operasikan()
}

func main() {
	tv := Televisi{
		Merek: "Samsung",
	}

	kipas := KipasAngin{
		Kecepatan: 3,
	}

	TampilkanElektronik(tv)
	TampilkanElektronik(kipas)
}