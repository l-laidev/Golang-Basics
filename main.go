package main

import (
	"booking-app/helper" // explicitly tell this is our module's package, not a built-in one
	"fmt"
)

var conferenceName string = "Go Conference"
var bookings = make([]UserData, 0) // initial size = 0

const conferenceTickets = 3

var remainingTickets uint = conferenceTickets

// mixed data types
// can also create a new type based on string, int, etc
type UserData struct {
	firstName   string
	lastName    string
	email       string
	userTickets uint
}

func main() {
	greetUsers()

	for remainingTickets > 0 {
		firstName, lastName, userTickets, email := readUser()
		isNameValid, isEmailValid, isTicketsValid := helper.ValidateInput(firstName, lastName, email, userTickets, remainingTickets)

		if isNameValid && isEmailValid && isTicketsValid {
			remainingTickets = bookTicket(firstName, lastName, email, userTickets)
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

func greetUsers() {
	fmt.Printf("Welcome to %v booking application!\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, with %v tickets left.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend.")
}

func extractFirstNames() []string {
	firstNames := []string{}

	for _, booking := range bookings {
		var firstName = booking.firstName
		firstNames = append(firstNames, firstName)
	}
	return firstNames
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

func bookTicket(firstName string, lastName string, email string, userTickets uint) uint {
	// var userData = make(map[string]string)
	// userData["firstName"] = firstName
	// userData["lastName"] = lastName
	// userData["userTickets"] = strconv.FormatUint(uint64(userTickets), 10) // all values must be of the same type
	// userData["email"] = email

	var userData = UserData{
		firstName:   firstName,
		lastName:    lastName,
		userTickets: userTickets,
		email:       email,
	}

	bookings = append(bookings, userData)
	remainingTickets = remainingTickets - userTickets

	fmt.Printf("List of Bookings: %v\n", bookings)
	fmt.Println("Bookings By:", extractFirstNames())
	fmt.Println(remainingTickets, "tickets left.")

	return remainingTickets
}
