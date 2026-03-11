package main

import (
	"fmt"
	"strings"
)

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets = 3
	var remainingTickets uint = conferenceTickets
	bookings := []string{}

	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, with %v tickets left.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")

	for {
		var firstName string
		var lastName string
		var userTickets uint

		fmt.Printf("First name? ")
		fmt.Scan(&firstName)
		fmt.Printf("Last name? ")
		fmt.Scan(&lastName)
		fmt.Printf("How many tickets? ")
		fmt.Scan(&userTickets)

		if userTickets > remainingTickets {
			fmt.Printf("We only have %v tickets, so you can't book %v tickets.\n", remainingTickets, userTickets)
			continue
		}

		bookings = append(bookings, firstName+" "+lastName)
		remainingTickets = remainingTickets - userTickets

		firstNames := []string{}
		fmt.Println("Bookings:")
		// we get index and the value
		// index is ignored
		for _, booking := range bookings {
			var names = strings.Fields(booking)
			var firstName = names[0]
			fmt.Printf("- %v\n", firstName)
			firstNames = append(firstNames, firstName)
		}
		fmt.Println(remainingTickets, "tickets left.")

		if remainingTickets == 0 {
			fmt.Println("Our conference is booked. Come back next year!")
			break
		}
	}
}
