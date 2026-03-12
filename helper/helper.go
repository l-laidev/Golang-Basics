package helper

import "strings"

// capitlizing means exporting this
func ValidateInput(firstName string, lastName string, email string, userTickets uint, remainingTickets uint) (bool, bool, bool) {
	var isNameValid bool = len(firstName) >= 3 && len(lastName) >= 3
	isEmailValid := strings.Contains(email, "@")
	isTicketsValid := userTickets > 0 && userTickets <= remainingTickets

	return isNameValid, isEmailValid, isTicketsValid
}
