package main

import (
	"fmt"
	"math"
)

func main() {
	//	fmt.Printf("Привіт")
	// var userHeight = 1.9
	// var userKg float64 = 100
	userHeight := 1.9
	userKg := 100.0
	fmt.Println("____Калькулятор індексу маси тіла (ІМТ)____")
	// 	fmt.Print(`____Калькулятор індексу маси тіла (ІМТ)____
	// Введіть ваш ріст в сантиметрах: `)
	fmt.Print("Введіть ваш ріст в сантиметрах: ")
	fmt.Scan(&userHeight)
	fmt.Print("Введіть вашу вагу: ")
	fmt.Scan(&userKg)
	IMT := calculateIMT(userKg, userHeight)
	outputResult(IMT)
}

func outputResult(IMT float64) {
	result := fmt.Sprintf("Ваш індекс ваги тіла: %.0f%%", IMT)
	fmt.Println(result)
}

func calculateIMT(userKg float64, userHeight float64) float64 {
	const IMTPower = 2
	IMT := userKg / math.Pow(userHeight/100, IMTPower)
	return IMT
}
