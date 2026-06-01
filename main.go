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
	fmt.Print("____Калькулятор індексу маси тіла (ІМТ)____\n")
	fmt.Print("Введіть ваш ріст в метрах: ")
	fmt.Scan(&userHeight)
	fmt.Print("Введіть вашу вагу: ")
	fmt.Scan(&userKg)
	IMT := userKg / math.Pow(userHeight, IMTPower)
	fmt.Print("Ваш індекс ваги тіла: ")
	fmt.Printf("%.2f%%", IMT)
}
