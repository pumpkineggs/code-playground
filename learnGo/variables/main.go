package main

import "fmt"

func main() {

	const base_price_monthly float64 = 999.99

	var discount = 0.15
	var total_price float64
	monthes := 12
	var plan = "Premium"

	total_price = base_price_monthly * float64(monthes)
	total_price = total_price - (total_price * discount)

	fmt.Println("===== RECEIPT GoFIX =====")
	fmt.Printf("Plan name: %s\n", plan)
	fmt.Printf("Monthes: %d\n", monthes)
	fmt.Printf("Base price: %v\n", base_price_monthly)
	fmt.Printf("Doscount: %v\n", discount*100)
	fmt.Printf("Total price: %.3f\n", total_price)

}
