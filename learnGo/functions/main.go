package main

import (
	"fmt"
	"strconv"
)

func ticketPrice(base_price_rur int, evening, weekend bool) int {

	fee := 0
	weekend_fee := 50
	evening_fee := 100

	if evening {
		fee += evening_fee
	}

	if weekend {
		fee += weekend_fee
	}

	return fee + base_price_rur

}

func formatReceipt(movie_name string, tickets_num, ticket_full_price int) (receipt_text string, total_price int) {

	total_price = ticket_full_price * tickets_num

	receipt_text = fmt.Sprintf(
		"MOVIE: %s\n"+
			"TICKETS NUMBER: %d\n"+
			"TOTAL: %d\n",
		movie_name, tickets_num, total_price)

	return receipt_text, total_price

}

func isAllowed(client_age int, content_rating string) bool {

	allow := false
	s := content_rating
	s = s[:len(s)-1]
	r_int, err := strconv.Atoi(s)

	if err != nil {
		fmt.Println("String to int error: ", err)
	}

	if client_age >= r_int {
		allow = true
	} else {
		allow = false
	}

	return allow

}

func main() {
	var r_text string
	var t_price int
	var total_price int
	println("Ticket full price: ", ticketPrice(100, false, true))

	t_price = ticketPrice(100, false, true)
	r_text, total_price = formatReceipt("AVENGERS", 2, t_price)

	fmt.Printf(r_text)
	fmt.Printf("Printing total price var: %d\n", total_price)

	fmt.Println("Allowed to watch: ", isAllowed(12, "15+"))

}
