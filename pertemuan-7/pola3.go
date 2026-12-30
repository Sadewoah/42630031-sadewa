package main
import fmt

func main (){
	counter :=1
	for {
		fmt.Println("Memproses permintaan server...")
		if counter >= 3{
			fmt.Println("Batas Maksimal Tercapai: Menghentikan proses.")
			break
		}
		counter++
	}
}