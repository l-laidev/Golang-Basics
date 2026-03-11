package main

import "fmt"

func main() {
	var conferenceName = "Go Conference"
	const conferenceTickets = 50
	var remainingTickets = conferenceTickets

	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, with %v tickets left.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")

	var userName string
	var userTickets uint

	userName = "Tom"
	userTickets = 15
	fmt.Printf("User %v booked %v tickets.\n", userName, userTickets)
	fmt.Printf("Types: %T, %T, %T\n", conferenceName, conferenceTickets, remainingTickets)
}
