package main

import "fmt"

type BisaBerjalan interface {
	Jalankan()
}

type Mobil struct {
	Merek string
}

type SepedaMotor struct {
	Merek string
}

func (m Mobil) Jalankan() {
	fmt.Println("Mobil", m.Merek, "berjalan menggunakan empat roda.")
}

func (s SepedaMotor) Jalankan() {
	fmt.Println("Sepeda motor", s.Merek, "berjalan menggunakan dua roda.")
}

func main() {
	mobil := Mobil{
		Merek: "Toyota",
	}

	motor := SepedaMotor{
		Merek: "Honda",
	}

	var kendaraan1 BisaBerjalan = mobil
	var kendaraan2 BisaBerjalan = motor

	kendaraan1.Jalankan()
	kendaraan2.Jalankan()
}