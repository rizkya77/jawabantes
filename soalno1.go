package main

import (
    "fmt"
    "math"
    )


func factorial(n int) int {
    
    if n == 0 {
        return 1
    }
    
    return n * factorial(n-1)
}

func main() {
    var num int

	fmt.Print("Masukan angka: ")
	_, err := fmt.Scanln(&num) 

	if err != nil {
		fmt.Println("input salah, harus berupa angka.")
		return
	}

    result := math.Round((float64(factorial(num)) / math.Pow(2,float64(num))))
    fmt.Printf("Hasil dari faktorial %d dibagi 2^%d adalah %.2f\n", num ,num , result)

}