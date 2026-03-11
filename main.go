package main

import "fmt"

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets = 50
	remainingTickets := conferenceTickets

	// var bookings = [50]string{"A", "B", "C"}
	// var bookings = [50]string{}
	var bookings [50]string

	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, with %v tickets left.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")

	var firstName string
	var lastName string

	fmt.Printf("First name? ")
	fmt.Scan(&firstName)
	fmt.Printf("Last name? ")
	fmt.Scan(&lastName)

	bookings[0] = firstName + " " + lastName
	fmt.Println(bookings[0])
	fmt.Println(len(bookings))
	fmt.Printf("%T\n", bookings[0])
}
