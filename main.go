package main

import (
	"fmt"
	"math"
)

func main() {

	// for i := 0; i < 10; i++ {
	// 	if i == 5 {
	// 		// break // вихід из цикла при достижении i == 5
	// 		continue
	// 	}
	// 	fmt.Printf("%d\n", i)
	// }

	//	fmt.Printf("Привіт")
	// var userHeight = 1.9
	// var userKg float64 = 100
	fmt.Println("____Калькулятор індексу маси тіла (ІМТ)____")
	// 	fmt.Print(`____Калькулятор індексу маси тіла (ІМТ)____
	// Введіть ваш ріст в сантиметрах: `)
	userKg, userHeight := getUserInput()
	IMT := calculateIMT(userKg, userHeight)
	// if IMT < 16 {
	// 	fmt.Println("Ваш індекс маси тіла нижче 16. Рекомендується звернутися до лікаря.")
	// } else if IMT < 18.5 {
	// 	fmt.Println("Ваш індекс маси тіла від 16 до 18.5. У вас недостатня вага.")
	// } else if IMT < 25 {
	// 	fmt.Println("Ваш індекс маси тіла від 18.5 до 25. У вас нормальна вага.")
	// } else if IMT < 30 {
	// 	fmt.Println("Ваш індекс маси тіла від 25 до 30. У вас надлишкова вага.")
	// } else {
	// 	fmt.Println("Ваш індекс маси тіла 30 або вище. Рекомендується звернутися до лікаря.")
	// }

	outputResult(IMT)
}

func outputResult(IMT float64) {
	result := fmt.Sprintf("Ваш індекс ваги тіла: %.0f%%", IMT)
	fmt.Println(result)
	switch {
	case IMT < 16:
		fmt.Println("Ваш індекс маси тіла нижче 16. Рекомендується звернутися до лікаря.")
	case IMT < 18.5:
		fmt.Println("Ваш індекс маси тіла від 16 до 18.5. У вас недостатня вага.")
	case IMT < 25:
		fmt.Println("Ваш індекс маси тіла від 18.5 до 25. У вас нормальна вага.")
	case IMT < 30:
		fmt.Println("Ваш індекс маси тіла від 25 до 30. У вас надлишкова вага.")
	default:
		fmt.Println("Ваш індекс маси тіла 30 або вище. Рекомендується звернутися до лікаря.")
	}

}

func calculateIMT(userKg float64, userHeight float64) float64 {
	const IMTPower = 2
	IMT := userKg / math.Pow(userHeight/100, IMTPower)
	return IMT
}

func getUserInput() (float64, float64) {
	userHeight := 1.9
	userKg := 100.0
	fmt.Print("Введіть ваш ріст в сантиметрах: ")
	fmt.Scan(&userHeight)
	fmt.Print("Введіть вашу вагу: ")
	fmt.Scan(&userKg)
	return userKg, userHeight
}
