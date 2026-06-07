package main

import (
	"fmt"
	"math"
)

func main() {
	//	fmt.Printf("Привіт")
	// var userHeight = 1.9
	// var userKg float64 = 100
	const IMTPower = 2
	userHeight := 1.9
	userKg := 100.0
	fmt.Println("____Калькулятор індексу маси тіла (ІМТ)____")
	// 	fmt.Print(`____Калькулятор індексу маси тіла (ІМТ)____
	// Введіть ваш ріст в сантиметрах: `)
	fmt.Print("Введіть ваш ріст в сантиметрах: ")
	fmt.Scan(&userHeight)
	fmt.Print("Введіть вашу вагу: ")
	fmt.Scan(&userKg)
	IMT := userKg / math.Pow(userHeight/100, IMTPower)
	outputResult(IMT)
}

func outputResult(imt float64) {
	result := fmt.Sprintf("Ваш індекс ваги тіла: %.0f%%", imt)
	fmt.Println(result)
}
