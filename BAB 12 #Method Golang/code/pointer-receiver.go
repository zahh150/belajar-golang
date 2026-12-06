package main

import "fmt"

type Perpustakaan struct {
	JudulBuku string
	Jumlah    int
}

func (p *Perpustakaan) TambahBuku(jumlah int) {
	p.Jumlah += jumlah
}

func main() {
	buku := Perpustakaan{
		JudulBuku: "Laskar Cinta",
		Jumlah:    20,
	}

	fmt.Println("Judul Buku:", buku.JudulBuku)
	fmt.Println("Jumlah sebelum ditambah:", buku.Jumlah)

	buku.TambahBuku(15)

	fmt.Println("Jumlah setelah ditambah:", buku.Jumlah)
}