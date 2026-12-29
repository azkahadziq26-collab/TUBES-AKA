package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/guptarohit/asciigraph"
)

const (
	gulaBawah     = 100
	gulaAtas      = 125
	jumlahUlang   = 10000
	jumlahPutaran = 10
)

type Pasien struct {
	ID     int
	Usia   int
	Gender string
	Gula   int
	Status string
}

func bacaDataset(namaFile string) ([]Pasien, error) {
	file, err := os.Open(namaFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	baris, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(baris) < 2 {
		return nil, fmt.Errorf("dataset kosong")
	}

	kolom := map[string]int{}
	for i, nama := range baris[0] {
		kolom[nama] = i
	}

	data := make([]Pasien, 0, len(baris)-1)
	for i, b := range baris[1:] {
		usia, _ := strconv.Atoi(b[kolom["age"]])
		gula, _ := strconv.Atoi(b[kolom["glucose_fasting"]])
		data = append(data, Pasien{
			ID:     i + 1,
			Usia:   usia,
			Gender: b[kolom["gender"]],
			Gula:   gula,
			Status: b[kolom["diabetes_stage"]],
		})
	}
	return data, nil
}

func insertionSort(data []Pasien) []Pasien {
	hasil := make([]Pasien, len(data))
	copy(hasil, data)

	for i := 1; i < len(hasil); i++ {
		kunci := hasil[i]
		j := i - 1
		for j >= 0 && hasil[j].Gula > kunci.Gula {
			hasil[j+1] = hasil[j]
			j--
		}
		hasil[j+1] = kunci
	}
	return hasil
}

func binarySearchIteratif(data []Pasien, target int) (int, int) {
	kiri, kanan := 0, len(data)-1
	langkah := 0

	for kiri <= kanan {
		tengah := kiri + (kanan-kiri)/2
		langkah++

		if data[tengah].Gula == target {
			return tengah, langkah
		} else if data[tengah].Gula < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1, langkah
}

func binarySearchRekursif(data []Pasien, target, kiri, kanan, langkah int) (int, int) {
	if kiri > kanan {
		return -1, langkah
	}
	tengah := kiri + (kanan-kiri)/2
	langkah++

	if data[tengah].Gula == target {
		return tengah, langkah
	} else if data[tengah].Gula < target {
		return binarySearchRekursif(data, target, tengah+1, kanan, langkah)
	}
	return binarySearchRekursif(data, target, kiri, tengah-1, langkah)
}

func batasBawahIteratif(data []Pasien, target int) int {
	kiri, kanan := 0, len(data)-1
	for kiri <= kanan {
		tengah := kiri + (kanan-kiri)/2
		if data[tengah].Gula < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return kiri
}

func batasBawahRekursif(data []Pasien, target, kiri, kanan int) int {
	if kiri > kanan {
		return kiri
	}
	tengah := kiri + (kanan-kiri)/2
	if data[tengah].Gula < target {
		return batasBawahRekursif(data, target, tengah+1, kanan)
	}
	return batasBawahRekursif(data, target, kiri, tengah-1)
}

func cariRentangIteratif(data []Pasien, bawah, atas int) (int, int) {
	awal := batasBawahIteratif(data, bawah)
	akhir := batasBawahIteratif(data, atas+1) - 1
	return awal, akhir
}

func cariRentangRekursif(data []Pasien, bawah, atas int) (int, int) {
	awal := batasBawahRekursif(data, bawah, 0, len(data)-1)
	akhir := batasBawahRekursif(data, atas+1, 0, len(data)-1) - 1
	return awal, akhir
}

func ukurSekali(fungsi func()) float64 {
	total := 0
	mulai := time.Now()
	for time.Since(mulai) < 50*time.Millisecond {
		for i := 0; i < jumlahUlang; i++ {
			fungsi()
		}
		total += jumlahUlang
	}
	return float64(time.Since(mulai).Nanoseconds()) / float64(total)
}

func ukurWaktu(fungsi func()) float64 {
	tercepat := ukurSekali(fungsi)
	for putaran := 2; putaran <= jumlahPutaran; putaran++ {
		tercepat = min(tercepat, ukurSekali(fungsi))
	}
	return tercepat
}

func bacaTeks(input *bufio.Reader, pesan string) string {
	fmt.Print(pesan)
	teks, err := input.ReadString('\n')
	if err != nil && teks == "" {
		os.Exit(0)
	}
	return strings.TrimSpace(teks)
}

func bacaAngka(input *bufio.Reader, pesan string, minimal, maksimal, nilaiDefault int) int {
	for {
		teks := bacaTeks(input, pesan)
		if teks == "" {
			teks = strconv.Itoa(nilaiDefault)
		}
		angka, err := strconv.Atoi(teks)
		if err == nil && angka >= minimal && angka <= maksimal {
			return angka
		}
		fmt.Printf("Masukkan angka %d sampai %d.\n", minimal, maksimal)
	}
}

func tampilSampel(data []Pasien, awal, akhir int) {
	if akhir < awal {
		fmt.Println("Tidak ada pasien yang cocok.")
		return
	}
	fmt.Printf("Ada %d pasien yang cocok. Contoh (maksimal 5):\n", akhir-awal+1)
	for i := awal; i <= akhir && i < awal+5; i++ {
		p := data[i]
		fmt.Printf("  ID: %d | Usia: %d | %s | Gula: %d | %s\n", p.ID, p.Usia, p.Gender, p.Gula, p.Status)
	}
}

func menuCari(input *bufio.Reader, data []Pasien, rekursif bool) {
	nama := "ITERATIF"
	if rekursif {
		nama = "REKURSIF"
	}

	n := bacaAngka(input, fmt.Sprintf("Ukuran input N (1-%d): ", len(data)), 1, len(data), 0)
	fmt.Printf("Mengurutkan %d data dengan Insertion Sort...\n", n)
	urut := insertionSort(data[:n])

	fmt.Println("1. Cari satu nilai")
	fmt.Println("2. Cari rentang nilai")
	jenis := bacaAngka(input, "Pilih: ", 1, 2, 0)

	if jenis == 1 {
		target := bacaAngka(input, "Nilai gula yang dicari: ", 0, 1000, -1)

		var posisi, langkah int
		var waktu float64
		if rekursif {
			waktu = ukurWaktu(func() { posisi, langkah = binarySearchRekursif(urut, target, 0, len(urut)-1, 0) })
		} else {
			waktu = ukurWaktu(func() { posisi, langkah = binarySearchIteratif(urut, target) })
		}

		fmt.Printf("\n[%s | N=%d] %.2f ns, %d langkah\n", nama, n, waktu, langkah)
		if posisi == -1 {
			fmt.Println("Nilai tidak ditemukan.")
			return
		}

		awal, akhir := cariRentangIteratif(urut, target, target)
		if rekursif {
			awal, akhir = cariRentangRekursif(urut, target, target)
		}
		tampilSampel(urut, awal, akhir)
		return
	}

	bawah := bacaAngka(input, fmt.Sprintf("Nilai minimum (Enter = %d): ", gulaBawah), 0, 1000, gulaBawah)
	defaultAtas := max(gulaAtas, bawah)
	atas := bacaAngka(input, fmt.Sprintf("Nilai maksimum (Enter = %d): ", defaultAtas), bawah, 1000, defaultAtas)

	cariRentang := cariRentangIteratif
	if rekursif {
		cariRentang = cariRentangRekursif
	}

	var awal, akhir int
	waktu := ukurWaktu(func() { awal, akhir = cariRentang(urut, bawah, atas) })

	fmt.Printf("\n[%s | N=%d] %.2f ns\n", nama, n, waktu)
	tampilSampel(urut, awal, akhir)
}

func tampilGrafik(judul string, iteratif, rekursif []float64, label []string) {
	fmt.Println("\n" + judul)
	fmt.Println(asciigraph.PlotMany(
		[][]float64{iteratif, rekursif},
		asciigraph.Height(10),
		asciigraph.Width(60),
		asciigraph.LowerBound(0),
		asciigraph.SeriesColors(asciigraph.Cyan, asciigraph.Yellow),
		asciigraph.SeriesLegends("Iteratif", "Rekursif"),
		asciigraph.Caption("N: "+strings.Join(label, ", ")),
	))
}

func menuBanding(input *bufio.Reader, data []Pasien) {
	daftarN := []int{1, 10, 50, 100, 500, 1000, 5000, 10000, 50000, 100000}

	teks := bacaTeks(input, "Daftar N dari kecil ke besar, pisahkan spasi (Enter = default): ")
	if teks != "" {
		daftarN = nil
		for _, s := range strings.Fields(teks) {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > len(data) {
				fmt.Println("Dilewati:", s)
				continue
			}
			daftarN = append(daftarN, n)
		}
	}

	var validN []int
	var label []string
	for _, n := range daftarN {
		if n > len(data) {
			continue
		}
		validN = append(validN, n)
		label = append(label, strconv.Itoa(n))
	}

	if len(validN) == 0 {
		fmt.Println("Tidak ada N yang valid.")
		return
	}

	daftarUrut := make([][]Pasien, len(validN))
	for k, n := range validN {
		fmt.Printf("Mengurutkan N=%d dengan Insertion Sort...\n", n)
		daftarUrut[k] = insertionSort(data[:n])
	}

	jumlah := len(daftarUrut)
	bestIter := make([]float64, jumlah)
	bestRek := make([]float64, jumlah)
	worstIter := make([]float64, jumlah)
	worstRek := make([]float64, jumlah)
	langkahBest := make([]int, jumlah)
	langkahWorst := make([]int, jumlah)

	fmt.Println("Sedang mengukur waktu pencarian, harap tunggu...")
	for putaran := 1; putaran <= jumlahPutaran; putaran++ {
		fmt.Printf("Putaran %d dari %d\n", putaran, jumlahPutaran)
		for k, urut := range daftarUrut {
			n := len(urut)
			targetBest := urut[(n-1)/2].Gula
			targetWorst := urut[n-1].Gula + 1

			bi := ukurSekali(func() { _, langkahBest[k] = binarySearchIteratif(urut, targetBest) })
			br := ukurSekali(func() { _, langkahBest[k] = binarySearchRekursif(urut, targetBest, 0, n-1, 0) })
			wi := ukurSekali(func() { _, langkahWorst[k] = binarySearchIteratif(urut, targetWorst) })
			wr := ukurSekali(func() { _, langkahWorst[k] = binarySearchRekursif(urut, targetWorst, 0, n-1, 0) })

			if putaran == 1 {
				bestIter[k], bestRek[k], worstIter[k], worstRek[k] = bi, br, wi, wr
				continue
			}
			bestIter[k] = min(bestIter[k], bi)
			bestRek[k] = min(bestRek[k], br)
			worstIter[k] = min(worstIter[k], wi)
			worstRek[k] = min(worstRek[k], wr)
		}
	}

	tabel := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tabel, "N\tBest Iter (ns)\tBest Rek (ns)\tWorst Iter (ns)\tWorst Rek (ns)\tLangkah Best\tLangkah Worst")
	for k := range daftarUrut {
		fmt.Fprintf(tabel, "%s\t%.2f\t%.2f\t%.2f\t%.2f\t%d\t%d\n",
			label[k], bestIter[k], bestRek[k], worstIter[k], worstRek[k], langkahBest[k], langkahWorst[k])
	}

	fmt.Println("\n=== TABEL RUNNING TIME ===")
	tabel.Flush()

	if len(label) < 2 {
		fmt.Println("\nGrafik butuh minimal 2 ukuran N.")
		return
	}
	tampilGrafik("=== GRAFIK BEST CASE (ns) ===", bestIter, bestRek, label)
	tampilGrafik("=== GRAFIK WORST CASE (ns) ===", worstIter, worstRek, label)
}

func main() {
	data, err := bacaDataset("diabetes_dataset.csv")
	if err != nil {
		fmt.Println("Gagal membaca dataset:", err)
		return
	}
	fmt.Printf("%d data pasien berhasil dimuat.\n", len(data))

	input := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=== PENCARIAN GULA DARAH PUASA ===")
		fmt.Println("1. Binary search iteratif")
		fmt.Println("2. Binary search rekursif")
		fmt.Println("3. Bandingkan (tabel + grafik)")
		fmt.Println("0. Keluar")

		switch bacaTeks(input, "Pilih menu: ") {
		case "1":
			menuCari(input, data, false)
		case "2":
			menuCari(input, data, true)
		case "3":
			menuBanding(input, data)
		case "0":
			return
		default:
			fmt.Println("Menu tidak ada.")
		}
	}
}
