package main

import (
	"car_rental_course/internal/service"
	"car_rental_course/internal/ui"
)

func main() {
	rentalService := service.NewRentalService()
	consoleUI := ui.NewConsoleUI(rentalService)
	consoleUI.Run()
}
