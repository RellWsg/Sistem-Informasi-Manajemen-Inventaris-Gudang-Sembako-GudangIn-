package main
import "fmt"

const NMAX = 100
type Barang struct{
	kode string
	nama string
	stok int
	harga int
}
type tabBarang [NMAX]Barang

func TampilkanBarang(A tabBarang, n int) {
	fmt.Println("\nDAFTAR INVENTARIS")
	
	fmt.Println("-------------------------------------------------------------------------")
	fmt.Printf("%-7s | %-35s | %-6s | %-15s\n", "Kode", "Nama", "Stok", "Harga")
	fmt.Println("-------------------------------------------------------------------------")
	
	var i int
	for i = 0; i < n; i++ {
		fmt.Printf("%-7s | %-35s | %-6d | Rp. %-10d\n", A[i].kode, A[i].nama, A[i].stok, A[i].harga)
	}
	fmt.Println("-------------------------------------------------------------------------")
}


func TambahBarang(A *tabBarang, n *int){
	fmt.Println()
	fmt.Print("Kode Barang: ")
	fmt.Scan(&A[*n].kode)
	
	fmt.Print("Nama Barang : ")
	fmt.Scan(&A[*n].nama)
	
	fmt.Print("Harga Barang : ")
	fmt.Scan(&A[*n].harga)

	fmt.Print("Stok Barang : ")
	fmt.Scan(&A[*n].stok)
	
	*n = *n + 1	
	fmt.Println()
	fmt.Println("Barang berhasil ditambahkan!")
}

func UbahBarang(A *tabBarang, idx int, pilihan string, nilaiBaru int) {
	if pilihan == "Stok" || pilihan == "stok" {
		(*A)[idx].stok = nilaiBaru
	} else if pilihan == "Harga" || pilihan == "harga" {
		(*A)[idx].harga = nilaiBaru
	}
}

func CariBarang(A tabBarang, n int, k string) int{
	var i int
	
	for i = 0; i < n; i++{
		if A[i].kode == k{
			return i
		}
	}
	return -1
}

func HapusBarang(A *tabBarang, n *int, idx int) {
	var i int
	for i = idx; i < *n-1; i++ {
		(*A)[i] = (*A)[i+1]
	}
	*n = *n - 1
}

func StokTerbanyak(A tabBarang, n int)int{
	var i, idx int
	idx = 0
	
	for i = 1; i < n; i++{
		if A[i].stok > A[idx].stok{
			idx = i
		}
	}
	return idx
}

func StokTersedikit(A tabBarang, n int) int{
	var i, idx int
	idx = 0
	
	for i = 1; i < n; i++{
		if A[i].stok < A[idx].stok{
			idx = i
		}
	}
	return idx
}

func JumlahStok(A tabBarang, n int) int{
	if n == 0{
		return 0
	}
	return A[n-1].stok + JumlahStok(A, n-1)
}

func TotalAset(A tabBarang, n int) int {
	if n == 0 {
		return 0
	}
	return (A[n-1].stok * A[n-1].harga) + TotalAset(A, n-1)
}

func Selectionsort(A *tabBarang, n int, pilih string){
	var i, j, min int
	var temp Barang
	
	for i = 0; i < n-1; i++{
		min = i
		
		for j = i + 1; j < n; j++{
			if pilih == "Stok" || pilih == "stok"{
				if (*A)[j].stok <(*A)[min].stok{
					min = j
				}
			}
			if pilih == "Harga" || pilih == "harga"{
				if (*A)[j].harga <(*A)[min].harga{
					min = j
				}
			}
		}
		temp = (*A)[i]
		(*A)[i] = (*A)[min]
		(*A)[min] = temp
	}
}

func InsertionSort(A *tabBarang, n int, pilih string){
	var i, j int
	var temp Barang
	
	for i = 1; i < n; i++{
		temp = (*A)[i]
		j = i -1 
		
		if pilih == "Stok" || pilih == "stok"{
			for j >= 0 && (*A)[j].stok < temp.stok{
				(*A)[j+1] = (*A)[j]
				j--
			}
		}
		if pilih == "Harga" || pilih == "harga"{
			for j >= 0 && (*A)[j].harga < temp.harga{
				(*A)[j+1] = (*A)[j]
				j--
			}
		}
		(*A)[j+1] = temp
	}
}

func CariBarangNama(A tabBarang, n int, nama string) int {
	var i int
	for i = 0; i < n; i++ {
		if A[i].nama == nama {
			return i
		}
	}
	return -1
}

func BinarySearchKode(A tabBarang, n int, k string) int {
	var kr, kn, med int
	kr = 0
	kn = n - 1
	
	for kr <= kn {
		med = (kr + kn) / 2
		if A[med].kode == k {
			return med
		} else if A[med].kode < k {
			kr = med + 1
		} else {
			kn = med - 1
		}
	}
	return -1
}

func main() {
	var A tabBarang
	var n, idx int
	var input, pilih, kode string
	var lanjut bool
	lanjut = true
	
	for lanjut {

		fmt.Println("\n=== INVENTARIS BARANG ===")
		fmt.Println("1. Tambah Barang")
		fmt.Println("2. Tampilkan Barang")
		fmt.Println("3. Cari Barang")
		fmt.Println("4. Stok Terbanyak")
		fmt.Println("5. Stok Tersedikit")
		fmt.Println("6. Jumlah Stok")
		fmt.Println("7. Urutan Kecil Ke Besar")
		fmt.Println("8. Urutan Besar Ke Kecil")
		fmt.Println("9. Ubah Barang")
		fmt.Println("10.Hapus Barang")
		fmt.Println("11.Total Nilai Aset")
		fmt.Println("12.Keluar")
		fmt.Print("Masukkan angka perintah: ")
		fmt.Scan(&input)

		if input == "1" {
			TambahBarang(&A, &n)
			
		} else if input == "2" {
			TampilkanBarang(A, n)
			
		} else if input == "3" {
			var metode, nama string
			fmt.Println("\n--- PILIHAN METODE PENCARIAN ---")
			fmt.Println("1. Cari berdasarkan Kode (Binary Search)")
			fmt.Println("2. Cari berdasarkan Nama (Sequential Search)")
			fmt.Print("Pilih metode (1/2): ")
			fmt.Scan(&metode)

			idx = -1
			if metode == "1" {
				fmt.Print("Masukkan kode barang: ")
				fmt.Scan(&kode)
				idx = BinarySearchKode(A, n, kode)
			} else if metode == "2" {
				fmt.Print("Masukkan nama barang: ")
				fmt.Scan(&nama)
				idx = CariBarangNama(A, n, nama)
			}

			fmt.Println()
			if idx != -1 {
				fmt.Println("Barang ditemukan!")
				fmt.Println("Kode  :", A[idx].kode)
				fmt.Println("Nama  :", A[idx].nama)
				fmt.Println("Stok  :", A[idx].stok)
				fmt.Println("Harga : Rp.", A[idx].harga)
			} else {
				fmt.Println("Barang tidak ditemukan atau metode salah.")
			}
			
		} else if input == "4" {
			idx = StokTerbanyak(A, n)
			fmt.Println()
			fmt.Println("Barang dengan stok terbanyak:")
			fmt.Println("Kode  :", A[idx].kode)
			fmt.Println("Nama  :", A[idx].nama)
			fmt.Println("Stok  :", A[idx].stok)
			fmt.Println("Harga : Rp.", A[idx].harga)
			
		} else if input == "5" {
			idx = StokTersedikit(A, n)
			fmt.Println()
			fmt.Println("Barang dengan stok tersedikit:")
			fmt.Println("Kode  :", A[idx].kode)
			fmt.Println("Nama  :", A[idx].nama)
			fmt.Println("Stok  :", A[idx].stok)
			fmt.Println("Harga : Rp.", A[idx].harga)
			
		} else if input == "6" {
			fmt.Println("Total stok =", JumlahStok(A, n))
			
		} else if input == "7" {		
			fmt.Print("Urut Berdasarkan (Stok/Harga): ")
			fmt.Scan(&pilih)

			Selectionsort(&A, n, pilih)
			fmt.Println("Data berhasil diurutkan")
			TampilkanBarang(A, n)
			
		} else if input == "8" {
			fmt.Print("Urut Berdasarkan (Stok/Harga): ")
			fmt.Scan(&pilih)
			
			InsertionSort(&A, n, pilih)
			fmt.Println("Data berhasil diurutkan")
			TampilkanBarang(A, n)
			
			
			
		} else if input == "9" {
			fmt.Print("\nMasukkan kode barang yang ingin diubah: ")
			fmt.Scan(&kode)

			idx = CariBarang(A, n, kode)

			if idx != -1 {
				fmt.Println("Barang ditemukan!")
				fmt.Println("Nama           :", A[idx].nama)
				fmt.Println("Stok saat ini  :", A[idx].stok)
				fmt.Println("Harga saat ini : Rp.", A[idx].harga)

				fmt.Print("\nApa yang ingin diubah? (Stok/Harga): ")
				fmt.Scan(&pilih)

				if pilih == "Stok" || pilih == "stok" || pilih == "Harga" || pilih == "harga" {
					var nilaiBaru int
					fmt.Printf("Masukkan %s baru: ", pilih)
					fmt.Scan(&nilaiBaru)

					UbahBarang(&A, idx, pilih, nilaiBaru)

					fmt.Println("Data berhasil diperbarui!")
				} else {
					fmt.Println("Pilihan tidak valid. Batal mengubah data.")
				}
			} else {
				fmt.Println("Barang dengan kode", kode, "tidak ditemukan di inventaris.")
			}
			
			
			
			} else if input == "10" {
			fmt.Print("\nMasukkan kode barang yang ingin dihapus: ")
			fmt.Scan(&kode)

			idx = CariBarang(A, n, kode)

				if idx != -1 {
					fmt.Println("Barang ditemukan:", A[idx].nama)
					
					HapusBarang(&A, &n, idx)
					
					fmt.Println("Barang berhasil dihapus dari inventaris!")
				} else {
					fmt.Println("Barang dengan kode", kode, "tidak ditemukan.")
				}
			
			} else if input == "11" {
			fmt.Printf("Total nilai aset di gudang saat ini = Rp. %d\n", TotalAset(A, n))
			
			
			
			} else if input == "12" {
				var konfirmasi string
				fmt.Print("Apakah Anda yakin ingin keluar? (y/n): ")
				fmt.Scan(&konfirmasi)

				if konfirmasi == "Y" || konfirmasi == "y" {
					lanjut = false 
				} else {
					fmt.Println("Batal keluar. Kembali ke menu utama...")
				}
			} else {
				fmt.Println("Perintah tidak valid!")
			}
		}
	}