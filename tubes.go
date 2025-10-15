package main

// menambahkan komentar untuk tugas wawasan global

import "fmt"

type Medali struct {
	Emas, Perak, Perunggu int
}

type Negara struct {
	Nama   string
	ID     string
	Medali Medali
}

var dataNegara [100]Negara
var totalNegara int

func cariNegara(input string) int {
	for i := 0; i < totalNegara; i++ {
		if dataNegara[i].Nama == input || dataNegara[i].ID == input {
			return i
		}
	}
	return -1
}

func tambahNegara(nama string, id string) {
	if cariNegara(nama) == -1 && cariNegara(id) == -1 {
		if totalNegara < 100 {
			dataNegara[totalNegara] = Negara{Nama: nama, ID: id}
			totalNegara++
			fmt.Println("Negara ditambahkan")
		} else {
			fmt.Println("Kapasitas terpenuhi 100, tidak bisa nambah lagi.")
		}
	} else {
		fmt.Println("Negara atau ID sudah ada.")
	}
}

func hapusNegara(input string) {
	i := cariNegara(input)
	if i != -1 {
		for j := i; j < totalNegara-1; j++ {
			dataNegara[j] = dataNegara[j+1]
		}
		totalNegara--
		fmt.Println("Negara dihapus.")
	} else {
		fmt.Println("Negara tidak ditemukan")
	}
}

func aturMedali(input string, emas, perak, perunggu int) {
	i := cariNegara(input)
	if i != -1 {
		dataNegara[i].Medali = Medali{emas, perak, perunggu}
		fmt.Println("Data medali diupdate.")
	} else {
		fmt.Println("Negara tidak ditemukan")
	}
}

func resetMedali(input string) {
	i := cariNegara(input)
	if i != -1 {
		dataNegara[i].Medali = Medali{}
		fmt.Println("Medali direset.")
	} else {
		fmt.Println("Negara tidak ditemukan")
	}
}

func cariDanTampil(input string) {
	i := cariNegara(input)
	if i != -1 {
		n := dataNegara[i]
		fmt.Printf("\nNegara: %s (ID: %s)\nEmas: %d, Perak: %d, Perunggu: %d\n",
			n.Nama, n.ID, n.Medali.Emas, n.Medali.Perak, n.Medali.Perunggu)
	} else {
		fmt.Println("Negara tidak ditemukan")
	}
}

func tampilPeringkat() {
	for pass := 1; pass < totalNegara; pass++ {
		temp := dataNegara[pass]
		i := pass
		for i > 0 {
			m1 := dataNegara[i-1].Medali
			m2 := temp.Medali
			if m1.Emas < m2.Emas ||
				(m1.Emas == m2.Emas && m1.Perak < m2.Perak) ||
				(m1.Emas == m2.Emas && m1.Perak == m2.Perak && m1.Perunggu < m2.Perunggu) {
				dataNegara[i] = dataNegara[i-1]
				i--
			} else {
				break
			}
		}
		dataNegara[i] = temp
	}

	fmt.Println("\n--- Peringkat Negara ---")
	for i := 0; i < totalNegara; i++ {
		n := dataNegara[i]
		fmt.Printf("%d. %s (ID: %s) - Emas: %d, Perak: %d, Perunggu: %d\n",
			i+1, n.Nama, n.ID, n.Medali.Emas, n.Medali.Perak, n.Medali.Perunggu)
	}
}

func main() {
	var pilih int
	var nama, id string
	var emas, perak, perunggu int

	for {
		fmt.Println("\nMenu:")
		fmt.Println("1. Tambah Negara")
		fmt.Println("2. Hapus Negara")
		fmt.Println("3. Atur Medali")
		fmt.Println("4. Reset Medali")
		fmt.Println("5. Tampilkan Peringkat")
		fmt.Println("6. Keluar")
		fmt.Println("7. Cari Negara")
		fmt.Print("Pilih (1-7): ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			fmt.Print("Nama negara: ")
			fmt.Scan(&nama)
			fmt.Print("ID negara (misal +62): ")
			fmt.Scan(&id)
			tambahNegara(nama, id)
		} else if pilih == 2 {
			fmt.Print("Nama atau ID negara: ")
			fmt.Scan(&nama)
			hapusNegara(nama)
		} else if pilih == 3 {
			fmt.Print("Nama atau ID negara: ")
			fmt.Scan(&nama)
			fmt.Print("Jumlah emas, perak, perunggu: ")
			fmt.Scan(&emas, &perak, &perunggu)
			aturMedali(nama, emas, perak, perunggu)
		} else if pilih == 4 {
			fmt.Print("Nama atau ID negara: ")
			fmt.Scan(&nama)
			resetMedali(nama)
		} else if pilih == 5 {
			tampilPeringkat()
		} else if pilih == 6 {
			fmt.Println("sampai jumpa di pemograman selanjutnya...")
			return
		} else if pilih == 7 {
			fmt.Print("Nama atau ID negara yang dicari: ")
			fmt.Scan(&nama)
			cariDanTampil(nama)
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
