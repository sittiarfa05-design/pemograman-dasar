package main

import "fmt"

type Mahasiswa struct {
	Nama  string
	Umur  int
	Aktif bool
}
type Alamat struct {
	Kota  string
	Jalan string
}

type Mahasiswi struct {
	Nama   string
	Umur   int
	Alamat Alamat
}

func main() {
	var mhs1 Mahasiswa //membuat vaiabel dari struct
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true

	fmt.Println(mhs1)

	mhs2 := Mahasiswa{ //struct literal
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)

	mhs := Mahasiswi{ //struct di dalam struct
		Nama: "Citra",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}

	fmt.Println(mhs.Alamat.Kota) // Output: Bandung
	fmt.Println("Nama:", mhs.Nama)
	fmt.Println("Umur:", mhs.Umur)
	fmt.Println("Jalan:", mhs.Alamat.Jalan)
}
