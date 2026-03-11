package main

import (
	"fmt"
	"strings"
)

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets = 50
	remainingTickets := conferenceTickets
	bookings := []string{}

	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, with %v tickets left.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")

	for {
		var firstName string
		var lastName string

		fmt.Printf("First name? ")
		fmt.Scan(&firstName)
		fmt.Printf("Last name? ")
		fmt.Scan(&lastName)

		bookings = append(bookings, firstName+" "+lastName)
		fmt.Println(bookings[0])
		fmt.Println(len(bookings))
		fmt.Printf("%T\n", bookings[0])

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
	}
}
