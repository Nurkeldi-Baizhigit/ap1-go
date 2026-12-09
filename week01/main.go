package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	defer fmt.Println("done (defered 1)")
	defer fmt.Println("closing report (defered 2)")

	periods := []int{14, 0, -3, 45}
	for i, days := range periods {
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> valid=%t (%s)\n", i+1, days, ok, msg)
	}

	fmt.Println("\nВведите 3 числа(положительно, ноль, отрицательное)")
	for i := 1; i <= 3; i++ {
		var InputDays int
		fmt.Scan(&InputDays)
		ok, msg := loan.ValidatePeriod(InputDays)
		fmt.Printf("Ввод %d) %3d days -> valid=%t (%s)\n", i, InputDays, ok, msg)
	}

	reader := "teacher"
	switch reader {
	case "student":
		fmt.Println("Limit: 14 days")
	case "teacher":
		fmt.Println("Limit: 30 days")
	default:
		fmt.Println("Limit: 7 days")

	}
}
