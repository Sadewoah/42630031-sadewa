package main
import "fmt"

func main() {
    energi := 100

    for energi > 0 {
        fmt.Printf("Sistem beroperasi. Sisa energi: %d%%\n", energi)
        energi -= 30
    }
    fmt.Println("Sistem berhenti: Energi habis.")
}