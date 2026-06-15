package service

import (
	"car_rental_course/internal/domain"
	"encoding/json"
	"os"
)

type storageData struct {
	Clients []domain.Client `json:"clients"`
	Cars    []domain.Car    `json:"cars"`
	Rentals []domain.Rental `json:"rentals"`
}

func (service *RentalService) SaveToFile(path string) error {
	data := storageData{
		Clients: service.AllClients(),
		Cars:    service.AllCars(),
		Rentals: service.AllRentals(),
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0644)
}

func (service *RentalService) LoadFromFile(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var data storageData
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}

	loaded := NewRentalService()
	for _, client := range data.Clients {
		if err := loaded.AddClient(client); err != nil {
			return err
		}
	}
	for _, car := range data.Cars {
		available := car.Available
		if err := loaded.AddCar(car); err != nil {
			return err
		}
		stored := loaded.cars.Find(car.RegNumber)
		stored.Available = available
		loaded.cars.Update(*stored)
	}
	for _, rental := range data.Rentals {
		if loaded.clients.Find(rental.LicenseNumber) == nil || loaded.cars.Find(rental.RegNumber) == nil {
			continue
		}
		loaded.rentals.Add(rental)
	}

	service.clients = loaded.clients
	service.cars = loaded.cars
	service.rentals = loaded.rentals
	return nil
}
