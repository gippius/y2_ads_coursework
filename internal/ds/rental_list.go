package ds

import (
	"car_rental_course/internal/algorithms"
	"car_rental_course/internal/domain"
)

type rentalNode struct {
	rental domain.Rental
	next   *rentalNode
}

type RentalList struct {
	head *rentalNode
	size int
}

func (list *RentalList) Add(rental domain.Rental) {
	list.head = &rentalNode{rental: rental, next: list.head}
	list.size++
	list.Sort()
}

func (list *RentalList) RemoveByCar(regNumber string) bool {
	var prev *rentalNode
	current := list.head
	for current != nil {
		if current.rental.RegNumber == regNumber {
			if prev == nil {
				list.head = current.next
			} else {
				prev.next = current.next
			}
			list.size--
			return true
		}
		prev = current
		current = current.next
	}
	return false
}

func (list *RentalList) Clear() {
	list.head = nil
	list.size = 0
}

func (list *RentalList) IsEmpty() bool {
	return list.size == 0
}

func (list *RentalList) FindByCar(regNumber string) *domain.Rental {
	for current := list.head; current != nil; current = current.next {
		if current.rental.RegNumber == regNumber {
			return &current.rental
		}
	}
	return nil
}

func (list *RentalList) FindByClient(license string) *domain.Rental {
	for current := list.head; current != nil; current = current.next {
		if current.rental.LicenseNumber == license {
			return &current.rental
		}
	}
	return nil
}

func (list *RentalList) ToSlice() []domain.Rental {
	result := make([]domain.Rental, 0, list.size)
	for current := list.head; current != nil; current = current.next {
		result = append(result, current.rental)
	}
	return result
}

func (list *RentalList) Sort() {
	items := list.ToSlice()
	regNumbers := make([]string, len(items))
	grouped := make(map[string][]domain.Rental, len(items))
	for i, item := range items {
		regNumbers[i] = item.RegNumber
		grouped[item.RegNumber] = append(grouped[item.RegNumber], item)
	}
	algorithms.QuickSortStrings(regNumbers)
	sorted := make([]domain.Rental, 0, len(items))
	for _, regNumber := range regNumbers {
		queue := grouped[regNumber]
		sorted = append(sorted, queue[0])
		grouped[regNumber] = queue[1:]
	}
	list.rebuild(sorted)
}

func (list *RentalList) rebuild(items []domain.Rental) {
	list.head = nil
	list.size = 0
	for i := len(items) - 1; i >= 0; i-- {
		list.head = &rentalNode{rental: items[i], next: list.head}
		list.size++
	}
}
