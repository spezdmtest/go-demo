package main

import (
	"fmt"
	"math"
)

func main() {
	//	fmt.Printf("Привет")
	// var userHeight = 1.9
	// var userKg float64 = 100
	userHeight := 1.9
	userKg := 100.0

	IMT := userKg / math.Pow(userHeight, 2)
	fmt.Print(IMT)
}
