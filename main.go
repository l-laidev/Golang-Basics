package main

import "fmt"

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets = 50
	remainingTickets := conferenceTickets

	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, with %v tickets left.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")

	var userName string
	var userTickets uint
	fmt.Println("Pointers:", &userName, &userTickets)
	fmt.Scan(&userName)
	fmt.Scan(&userTickets)
	fmt.Printf("User %v booked %v tickets.\n", userName, userTickets)
}
