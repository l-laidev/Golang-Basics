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

	for remainingTickets > 0 {
		var firstName string
		var lastName string
		var userTickets uint
		var email string

		fmt.Printf("First name? ")
		fmt.Scan(&firstName)
		fmt.Printf("Last name? ")
		fmt.Scan(&lastName)
		fmt.Printf("Email? ")
		fmt.Scan(&email)
		fmt.Printf("How many tickets? ")
		fmt.Scan(&userTickets)

		var isNameValid bool = len(firstName) >= 2 && len(lastName) >= 2
		isEmailValid := strings.Contains(email, "@")
		isTicketsValid := userTickets > 0 && userTickets <= remainingTickets
		if isNameValid && isEmailValid && isTicketsValid {
			bookings = append(bookings, firstName+" "+lastName)
			remainingTickets = remainingTickets - userTickets

			firstNames := []string{}
			fmt.Println("Bookings:")

			for _, booking := range bookings {
				var names = strings.Fields(booking)
				var firstName = names[0]
				fmt.Printf("- %v\n", firstName)
				firstNames = append(firstNames, firstName)
			}
			fmt.Println(remainingTickets, "tickets left.")
		} else {
			if !isTicketsValid {
				fmt.Printf("We only have %v tickets, so you can't book %v tickets.\n", remainingTickets, userTickets)
			} else if !isNameValid {
				fmt.Println("Names must have at least 3 letters.")
			} else if !isEmailValid {
				fmt.Println("Invalid email.")
			}
		}

	}

	fmt.Println("Our conference is booked. Come back next year!")
}
