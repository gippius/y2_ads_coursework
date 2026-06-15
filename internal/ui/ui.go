package ui

import (
	"bufio"
	"car_rental_course/internal/domain"
	"car_rental_course/internal/service"
	"car_rental_course/internal/validation"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ConsoleUI struct {
	service *service.RentalService
	reader  *bufio.Reader
}

func NewConsoleUI(service *service.RentalService) *ConsoleUI {
	return &ConsoleUI{
		service: service,
		reader:  bufio.NewReader(os.Stdin),
	}
}

func (ui *ConsoleUI) Run() {
	for {
		ui.printMenu()
		choice := ui.readLine("Выберите действие: ")
		fmt.Println()
		switch choice {
		case "1":
			ui.addClient()
		case "2":
			ui.deleteClient()
		case "3":
			ui.printClients()
		case "4":
			ui.clearClients()
		case "5":
			ui.findClientByLicense()
		case "6":
			ui.findClientsByFragment()
		case "7":
			ui.addCar()
		case "8":
			ui.deleteCar()
		case "9":
			ui.printCars()
		case "10":
			ui.clearCars()
		case "11":
			ui.findCarByNumber()
		case "12":
			ui.findCarsByBrand()
		case "13":
			ui.sendCarToRepair()
		case "14":
			ui.returnCarFromRepair()
		case "15":
			ui.issueCar()
		case "16":
			ui.returnCar()
		case "17":
			ui.printRentals()
		case "18":
			ui.service.SeedDemoData()
			ui.success("демонстрационные данные добавлены")
		case "19":
			ui.saveToFile()
		case "20":
			ui.loadFromFile()
		case "0":
			fmt.Println("Работа завершена.")
			return
		default:
			ui.error("неизвестный пункт меню")
		}
		fmt.Println()
	}
}

func (ui *ConsoleUI) printMenu() {
	fmt.Println("=== Бюро проката автомобилей ===")
	fmt.Println("1. Зарегистрировать клиента")
	fmt.Println("2. Снять клиента с обслуживания")
	fmt.Println("3. Показать всех клиентов")
	fmt.Println("4. Очистить клиентов")
	fmt.Println("5. Найти клиента по номеру водительского удостоверения")
	fmt.Println("6. Найти клиентов по фрагменту ФИО или адреса")
	fmt.Println("7. Добавить автомобиль")
	fmt.Println("8. Удалить автомобиль")
	fmt.Println("9. Показать все автомобили")
	fmt.Println("10. Очистить автомобили")
	fmt.Println("11. Найти автомобиль по госномеру")
	fmt.Println("12. Найти автомобили по марке")
	fmt.Println("13. Отправить автомобиль в ремонт")
	fmt.Println("14. Зарегистрировать прибытие автомобиля из ремонта")
	fmt.Println("15. Выдать автомобиль клиенту")
	fmt.Println("16. Зарегистрировать возврат автомобиля")
	fmt.Println("17. Показать активные выдачи")
	fmt.Println("18. Добавить демонстрационные данные")
	fmt.Println("19. Сохранить данные в JSON")
	fmt.Println("20. Загрузить данные из JSON")
	fmt.Println("0. Выход")
}

func (ui *ConsoleUI) addClient() {
	license := ui.readLine("Номер водительского удостоверения (RR AA NNNNNN): ")
	if !validation.ValidLicense(license) {
		ui.error("номер водительского удостоверения не соответствует формату")
		return
	}
	client := domain.Client{
		LicenseNumber: license,
		FullName:      ui.readLine("ФИО: "),
		Passport:      ui.readLine("Паспортные данные: "),
		Address:       ui.readLine("Адрес: "),
	}
	ui.report(ui.service.AddClient(client), "клиент зарегистрирован")
}

func (ui *ConsoleUI) deleteClient() {
	license := ui.readLine("Номер водительского удостоверения: ")
	ui.report(ui.service.DeleteClient(license), "клиент снят с обслуживания")
}

func (ui *ConsoleUI) printClients() {
	clients := ui.service.AllClients()
	if len(clients) == 0 {
		fmt.Println("Клиенты не зарегистрированы.")
		return
	}
	fmt.Println("Клиенты (обратный обход АВЛ-дерева):")
	for _, client := range clients {
		fmt.Printf("- %s | %s | %s\n", client.LicenseNumber, client.FullName, client.Address)
	}
}

func (ui *ConsoleUI) clearClients() {
	ui.report(ui.service.ClearClients(), "данные о клиентах очищены")
}

func (ui *ConsoleUI) findClientByLicense() {
	license := ui.readLine("Номер водительского удостоверения: ")
	client, rental := ui.service.FindClient(license)
	if client == nil {
		ui.error("клиент не найден")
		return
	}
	fmt.Printf("Клиент: %s | %s | паспорт: %s | адрес: %s\n", client.LicenseNumber, client.FullName, client.Passport, client.Address)
	if rental != nil {
		fmt.Printf("Выдан автомобиль: %s, дата выдачи: %s, дата возврата: %s\n", rental.RegNumber, rental.IssueDate, rental.ReturnDate)
	} else {
		fmt.Println("Выданный автомобиль отсутствует.")
	}
}

func (ui *ConsoleUI) findClientsByFragment() {
	fragment := ui.readLine("Фрагмент ФИО или адреса: ")
	clients := ui.service.FindClientsByFragment(fragment)
	if len(clients) == 0 {
		ui.error("клиенты не найдены")
		return
	}
	for _, client := range clients {
		fmt.Printf("- %s | %s | %s\n", client.LicenseNumber, client.FullName, client.Address)
	}
}

func (ui *ConsoleUI) addCar() {
	regNumber := ui.readLine("Государственный номер (ANNNAA-NN): ")
	if !validation.ValidCarNumber(regNumber) {
		ui.error("государственный номер не соответствует формату")
		return
	}
	year, ok := ui.readInt("Год выпуска: ")
	if !ok {
		return
	}
	car := domain.Car{
		RegNumber: regNumber,
		Brand:     ui.readLine("Марка: "),
		Color:     ui.readLine("Цвет: "),
		Year:      year,
	}
	ui.report(ui.service.AddCar(car), "автомобиль добавлен")
}

func (ui *ConsoleUI) deleteCar() {
	regNumber := ui.readLine("Государственный номер: ")
	ui.report(ui.service.DeleteCar(regNumber), "автомобиль удален")
}

func (ui *ConsoleUI) printCars() {
	cars := ui.service.AllCars()
	if len(cars) == 0 {
		fmt.Println("Автомобили не добавлены.")
		return
	}
	for _, car := range cars {
		fmt.Printf("- %s | %s | %s | %d | наличие: %s\n", car.RegNumber, car.Brand, car.Color, car.Year, availabilityText(car.Available))
	}
}

func (ui *ConsoleUI) clearCars() {
	ui.report(ui.service.ClearCars(), "данные об автомобилях очищены")
}

func (ui *ConsoleUI) findCarByNumber() {
	regNumber := ui.readLine("Государственный номер: ")
	car, rental := ui.service.FindCar(regNumber)
	if car == nil {
		ui.error("автомобиль не найден")
		return
	}
	fmt.Printf("Автомобиль: %s | %s | %s | %d | наличие: %s\n", car.RegNumber, car.Brand, car.Color, car.Year, availabilityText(car.Available))
	if rental != nil {
		client, _ := ui.service.FindClient(rental.LicenseNumber)
		if client != nil {
			fmt.Printf("Выдан клиенту: %s | %s\n", client.LicenseNumber, client.FullName)
		}
	} else {
		fmt.Println("Автомобиль не выдан клиенту.")
	}
}

func (ui *ConsoleUI) findCarsByBrand() {
	brand := ui.readLine("Марка или ее фрагмент: ")
	cars := ui.service.FindCarsByBrand(brand)
	if len(cars) == 0 {
		ui.error("автомобили не найдены")
		return
	}
	for _, car := range cars {
		fmt.Printf("- %s | %s | %s | %d\n", car.RegNumber, car.Brand, car.Color, car.Year)
	}
}

func (ui *ConsoleUI) sendCarToRepair() {
	regNumber := ui.readLine("Государственный номер: ")
	ui.report(ui.service.SendCarToRepair(regNumber), "автомобиль отправлен в ремонт")
}

func (ui *ConsoleUI) returnCarFromRepair() {
	regNumber := ui.readLine("Государственный номер: ")
	ui.report(ui.service.ReturnCarFromRepair(regNumber), "прибытие автомобиля из ремонта зарегистрировано")
}

func (ui *ConsoleUI) issueCar() {
	license := ui.readLine("Номер водительского удостоверения клиента: ")
	regNumber := ui.readLine("Государственный номер автомобиля: ")
	issueDate := ui.readLine("Дата выдачи: ")
	returnDate := ui.readLine("Дата возврата: ")
	ui.report(ui.service.IssueCar(license, regNumber, issueDate, returnDate), "автомобиль выдан клиенту")
}

func (ui *ConsoleUI) returnCar() {
	regNumber := ui.readLine("Государственный номер автомобиля: ")
	ui.report(ui.service.ReturnCar(regNumber), "возврат автомобиля зарегистрирован")
}

func (ui *ConsoleUI) printRentals() {
	rentals := ui.service.AllRentals()
	if len(rentals) == 0 {
		fmt.Println("Активные выдачи отсутствуют.")
		return
	}
	fmt.Println("Активные выдачи (однонаправленный список, отсортирован по госномеру):")
	for _, rental := range rentals {
		fmt.Printf("- %s | клиент: %s | выдача: %s | возврат: %s\n", rental.RegNumber, rental.LicenseNumber, rental.IssueDate, rental.ReturnDate)
	}
}

func (ui *ConsoleUI) saveToFile() {
	path := ui.readLine("Имя файла JSON: ")
	if path == "" {
		path = "data.json"
	}
	ui.report(ui.service.SaveToFile(path), "данные сохранены")
}

func (ui *ConsoleUI) loadFromFile() {
	path := ui.readLine("Имя файла JSON: ")
	if path == "" {
		path = "data.json"
	}
	ui.report(ui.service.LoadFromFile(path), "данные загружены")
}

func (ui *ConsoleUI) readLine(prompt string) string {
	fmt.Print(prompt)
	value, _ := ui.reader.ReadString('\n')
	return strings.TrimSpace(value)
}

func (ui *ConsoleUI) readInt(prompt string) (int, bool) {
	raw := ui.readLine(prompt)
	value, err := strconv.Atoi(raw)
	if err != nil {
		ui.error("ожидалось целое число")
		return 0, false
	}
	return value, true
}

func (ui *ConsoleUI) report(err error, successMessage string) {
	if err != nil {
		ui.error(err.Error())
		return
	}
	ui.success(successMessage)
}

func (ui *ConsoleUI) success(message string) {
	fmt.Println("OK:", message)
}

func (ui *ConsoleUI) error(message string) {
	fmt.Println("Ошибка:", message)
}

func availabilityText(value bool) string {
	if value {
		return "истина"
	}
	return "ложь"
}
