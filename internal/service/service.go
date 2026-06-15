package service

import (
	"car_rental_course/internal/algorithms"
	"car_rental_course/internal/domain"
	"car_rental_course/internal/ds"
	"errors"
	"sort"
)

type RentalService struct {
	clients ds.ClientAVL
	cars    *ds.CarHashTable
	rentals ds.RentalList
}

func NewRentalService() *RentalService {
	return &RentalService{cars: ds.NewCarHashTable(17)}
}

func (service *RentalService) AddClient(client domain.Client) error {
	if client.LicenseNumber == "" {
		return errors.New("номер водительского удостоверения не может быть пустым")
	}
	if !service.clients.Insert(client) {
		return errors.New("клиент с таким номером водительского удостоверения уже существует")
	}
	return nil
}

func (service *RentalService) DeleteClient(license string) error {
	if service.rentals.FindByClient(license) != nil {
		return errors.New("нельзя снять клиента с обслуживания: у него есть выданный автомобиль")
	}
	if !service.clients.Delete(license) {
		return errors.New("клиент не найден")
	}
	return nil
}

func (service *RentalService) ClearClients() error {
	if !service.rentals.IsEmpty() {
		return errors.New("нельзя очистить клиентов: есть активные выдачи автомобилей")
	}
	service.clients.Clear()
	return nil
}

func (service *RentalService) FindClient(license string) (*domain.Client, *domain.Rental) {
	return service.clients.Find(license), service.rentals.FindByClient(license)
}

func (service *RentalService) FindClientsByFragment(fragment string) []domain.Client {
	var result []domain.Client
	service.clients.PostOrder(func(client *domain.Client) {
		if algorithms.DirectSearch(client.FullName, fragment) || algorithms.DirectSearch(client.Address, fragment) {
			result = append(result, *client)
		}
	})
	return result
}

func (service *RentalService) AllClients() []domain.Client {
	return service.clients.ToSlicePostOrder()
}

func (service *RentalService) AddCar(car domain.Car) error {
	if car.RegNumber == "" {
		return errors.New("государственный регистрационный номер не может быть пустым")
	}
	car.Available = true
	if !service.cars.Insert(car) {
		return errors.New("автомобиль с таким государственным номером уже существует")
	}
	return nil
}

func (service *RentalService) DeleteCar(regNumber string) error {
	if service.rentals.FindByCar(regNumber) != nil {
		return errors.New("нельзя удалить автомобиль: он выдан клиенту")
	}
	if !service.cars.Delete(regNumber) {
		return errors.New("автомобиль не найден")
	}
	return nil
}

func (service *RentalService) ClearCars() error {
	if !service.rentals.IsEmpty() {
		return errors.New("нельзя очистить автомобили: есть активные выдачи")
	}
	service.cars.Clear()
	return nil
}

func (service *RentalService) FindCar(regNumber string) (*domain.Car, *domain.Rental) {
	return service.cars.Find(regNumber), service.rentals.FindByCar(regNumber)
}

func (service *RentalService) FindCarsByBrand(brand string) []domain.Car {
	var result []domain.Car
	for _, car := range service.cars.All() {
		if algorithms.DirectSearch(car.Brand, brand) {
			result = append(result, car)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].RegNumber < result[j].RegNumber
	})
	return result
}

func (service *RentalService) AllCars() []domain.Car {
	cars := service.cars.All()
	sort.Slice(cars, func(i, j int) bool {
		return cars[i].RegNumber < cars[j].RegNumber
	})
	return cars
}

func (service *RentalService) SendCarToRepair(regNumber string) error {
	car := service.cars.Find(regNumber)
	if car == nil {
		return errors.New("автомобиль не найден")
	}
	if service.rentals.FindByCar(regNumber) != nil {
		return errors.New("нельзя отправить в ремонт автомобиль, который выдан клиенту")
	}
	if !car.Available {
		return errors.New("автомобиль уже недоступен")
	}
	car.Available = false
	service.cars.Update(*car)
	return nil
}

func (service *RentalService) ReturnCarFromRepair(regNumber string) error {
	car := service.cars.Find(regNumber)
	if car == nil {
		return errors.New("автомобиль не найден")
	}
	if service.rentals.FindByCar(regNumber) != nil {
		return errors.New("нельзя зарегистрировать прибытие из ремонта для автомобиля, который выдан клиенту")
	}
	car.Available = true
	service.cars.Update(*car)
	return nil
}

func (service *RentalService) IssueCar(license, regNumber, issueDate, returnDate string) error {
	client := service.clients.Find(license)
	if client == nil {
		return errors.New("клиент не найден")
	}
	car := service.cars.Find(regNumber)
	if car == nil {
		return errors.New("автомобиль не найден")
	}
	if !car.Available {
		return errors.New("автомобиль недоступен для выдачи")
	}
	if service.rentals.FindByClient(license) != nil {
		return errors.New("у клиента уже есть выданный автомобиль")
	}
	if service.rentals.FindByCar(regNumber) != nil {
		return errors.New("автомобиль уже выдан")
	}
	service.rentals.Add(domain.Rental{
		LicenseNumber: license,
		RegNumber:     regNumber,
		IssueDate:     issueDate,
		ReturnDate:    returnDate,
	})
	car.Available = false
	service.cars.Update(*car)
	return nil
}

func (service *RentalService) ReturnCar(regNumber string) error {
	car := service.cars.Find(regNumber)
	if car == nil {
		return errors.New("автомобиль не найден")
	}
	if !service.rentals.RemoveByCar(regNumber) {
		return errors.New("активная выдача для этого автомобиля не найдена")
	}
	car.Available = true
	service.cars.Update(*car)
	return nil
}

func (service *RentalService) AllRentals() []domain.Rental {
	return service.rentals.ToSlice()
}

func (service *RentalService) SeedDemoData() {
	_ = service.AddClient(domain.Client{"78 АВ 123456", "Иванов Сергей Петрович", "4012 123456", "Санкт-Петербург, Невский проспект, 10"})
	_ = service.AddClient(domain.Client{"47 ЕК 654321", "Петрова Анна Игоревна", "4015 654321", "Санкт-Петербург, улица Садовая, 7"})
	_ = service.AddClient(domain.Client{"99 МН 112233", "Сидоров Павел Андреевич", "4020 112233", "Гатчина, проспект 25 Октября, 3"})
	_ = service.AddCar(domain.Car{RegNumber: "А123ВС-78", Brand: "Toyota Corolla", Color: "Белый", Year: 2020})
	_ = service.AddCar(domain.Car{RegNumber: "М456ОН-47", Brand: "Kia Rio", Color: "Синий", Year: 2019})
	_ = service.AddCar(domain.Car{RegNumber: "С777ТУ-99", Brand: "Hyundai Solaris", Color: "Черный", Year: 2021})
}
