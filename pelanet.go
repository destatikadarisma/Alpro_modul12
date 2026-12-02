package main
import "fmt"
func main(){
	var status string
	var durasi int
	var jumlahBadai, totalDurasi int
	fmt.Scan(&status, &durasi)
	for status =="strom"{
		jumlahBadai++
		totalDurasi += durasi
		fmt.Scan(&status,&durasi)
	}
	fmt.Println("total strom =",jumlahBadai)
	fmt.Println("total durasi =",totalDurasi)

}