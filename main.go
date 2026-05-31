package main

import (
	"fmt"
	"math"
)

func main() {
	//	fmt.Printf("Привет")
	var userHeight = 1.9
	var userKg float64 = 100
	var IMT = userKg / math.Pow(userHeight, 2)
	fmt.Print(IMT)
}
