# Pencarian Gula Darah Puasa

Program Go untuk mencari data pasien berdasarkan gula darah puasa dari `diabetes_dataset.csv`. Data diurutkan dengan Insertion Sort, lalu dicari dengan Binary Search, baik satu nilai maupun rentang nilai (default 100–125 mg/dL).

Program ini juga membandingkan Binary Search iteratif dan rekursif. Untuk pencarian satu nilai, keduanya O(1) pada best case dan O(log n) pada worst case, tetapi versi rekursif membutuhkan memori tambahan untuk call stack.

## Cara Menjalankan

Pasang Go 1.21 atau lebih baru, letakkan `diabetes_dataset.csv` satu folder dengan `main.go`, lalu jalankan:

```bash
go mod init pencarian-gula-darah   # lewati jika go.mod sudah ada
go mod tidy
go run .
```

Setelah program berjalan, pilih menu:

- `1` pencarian iteratif
- `2` pencarian rekursif
- `3` perbandingan keduanya (tabel dan grafik)
- `0` keluar
