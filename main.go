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

	greetUsers(conferenceName, conferenceTickets, remainingTickets)

	for remainingTickets > 0 {
		firstName, lastName, userTickets, email := readUser()
		isNameValid, isEmailValid, isTicketsValid := validateInput(firstName, lastName, email, userTickets, remainingTickets)

		if isNameValid && isEmailValid && isTicketsValid {
			remainingTickets = bookTicket(bookings, firstName, lastName, userTickets, remainingTickets)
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

func greetUsers(conferenceName string, conferenceTickets int, remainingTickets uint) {
	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, with %v tickets left.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")
}

func extractFirstNames(bookings []string) []string {
	firstNames := []string{}

	for _, booking := range bookings {
		var names = strings.Fields(booking)
		var firstName = names[0]
		firstNames = append(firstNames, firstName)
	}
	return firstNames
}

func validateInput(firstName string, lastName string, email string, userTickets uint, remainingTickets uint) (bool, bool, bool) {
	var isNameValid bool = len(firstName) >= 3 && len(lastName) >= 3
	isEmailValid := strings.Contains(email, "@")
	isTicketsValid := userTickets > 0 && userTickets <= remainingTickets

	return isNameValid, isEmailValid, isTicketsValid
}

func readUser() (string, string, uint, string) {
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

	return firstName, lastName, userTickets, email
}

func bookTicket(bookings []string, firstName string, lastName string, userTickets uint, remainingTickets uint) uint {
	bookings = append(bookings, firstName+" "+lastName)
	remainingTickets = remainingTickets - userTickets

	fmt.Println("Bookings:", extractFirstNames(bookings))
	fmt.Println(remainingTickets, "tickets left.")

	return remainingTickets
}
