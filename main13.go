package main

import "fmt"

//contoh interface
type Manusia struct { //struct
	Nama string
}

type Robot struct { //struct
	Kode string
}
type BisaBerjalan interface {
	Jalan() //interface
}

func main() {

	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	Gerakkan(m)
	Gerakkan(r)
}

func (m Manusia) Jalan() { //method
	fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Jalan() { //method
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}
func Gerakkan(b BisaBerjalan) { //menggunakan interface
	b.Jalan()
}
