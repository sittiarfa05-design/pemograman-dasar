package main

import "fmt"

func main() {
	mhs := Mahasiswa{Nama: "Adit", Umur: 21}
	mhs.Perkenalan()
}

type Mahasiswa struct {
	Nama string
	Umur int
}

func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}
