package main
import "fmt"
func main(){
	var jam, jumlah, total, biyaya int
	fmt.Scan(&jam)
	for jam != 0 {
		biyaya = jam * 2000
		if jam >= 5{
			biyaya -=2000
		}
		total += biyaya
		jumlah++
		fmt.Scan(&jam)
	}
	fmt.Println(jumlah,total)
}