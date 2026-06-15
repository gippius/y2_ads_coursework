package service

import (
	"car_rental_course/internal/domain"
	"os"
	"testing"
)

func TestRentalServiceIssueAndReturn(t *testing.T) {
	service := NewRentalService()
	err := service.AddClient(domain.Client{LicenseNumber: "78 АВ 123456", FullName: "Иванов Сергей Петрович"})
	if err != nil {
		t.Fatal(err)
	}
	err = service.AddCar(domain.Car{RegNumber: "А123ВС-78", Brand: "Toyota", Color: "Белый", Year: 2020})
	if err != nil {
		t.Fatal(err)
	}
	err = service.IssueCar("78 АВ 123456", "А123ВС-78", "28.05.2026", "30.05.2026")
	if err != nil {
		t.Fatal(err)
	}
	car, rental := service.FindCar("А123ВС-78")
	if car == nil || rental == nil || car.Available {
		t.Fatal("expected issued car to be unavailable and linked with rental")
	}
	if err = service.ReturnCar("А123ВС-78"); err != nil {
		t.Fatal(err)
	}
	car, rental = service.FindCar("А123ВС-78")
	if car == nil || rental != nil || !car.Available {
		t.Fatal("expected returned car to be available and rental-free")
	}
}

func TestReturnCarFromRepairBlockedForIssuedCar(t *testing.T) {
	service := NewRentalService()
	if err := service.AddClient(domain.Client{LicenseNumber: "78 АВ 123456", FullName: "Иванов Сергей Петрович"}); err != nil {
		t.Fatal(err)
	}
	if err := service.AddCar(domain.Car{RegNumber: "А123ВС-78", Brand: "Toyota", Color: "Белый", Year: 2020}); err != nil {
		t.Fatal(err)
	}
	if err := service.IssueCar("78 АВ 123456", "А123ВС-78", "28.05.2026", "30.05.2026"); err != nil {
		t.Fatal(err)
	}
	if err := service.ReturnCarFromRepair("А123ВС-78"); err == nil {
		t.Fatal("expected return from repair to be blocked for issued car")
	}
}

func TestSaveAndLoad(t *testing.T) {
	service := NewRentalService()
	service.SeedDemoData()
	if err := service.IssueCar("78 АВ 123456", "А123ВС-78", "28.05.2026", "30.05.2026"); err != nil {
		t.Fatal(err)
	}
	file, err := os.CreateTemp("", "rental-data-*.json")
	if err != nil {
		t.Fatal(err)
	}
	path := file.Name()
	file.Close()
	defer os.Remove(path)

	if err := service.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	loaded := NewRentalService()
	if err := loaded.LoadFromFile(path); err != nil {
		t.Fatal(err)
	}
	car, rental := loaded.FindCar("А123ВС-78")
	if car == nil || rental == nil || car.Available {
		t.Fatal("expected issued car state to survive save/load")
	}
}
