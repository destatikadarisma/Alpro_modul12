package main
import "fmt"
func main() {
    var harga, jumlahMakanan, totalSebelumDiskon int

    fmt.Scan(&harga)
    for harga != 0 {
        jumlahMakanan++
        totalSebelumDiskon += harga
        fmt.Scan(&harga)
    }

    totalPembayaran := totalSebelumDiskon
    if totalSebelumDiskon >= 100000 {
        diskon := totalSebelumDiskon * 10 / 100
        totalPembayaran = totalSebelumDiskon - diskon
    }

    fmt.Println(jumlahMakanan, totalSebelumDiskon, totalPembayaran)
}
