package ds

import "car_rental_course/internal/domain"

type carSlotState int

const (
	emptySlot carSlotState = iota
	filledSlot
	deletedSlot
)

type carSlot struct {
	car   *domain.Car
	state carSlotState
}

type CarHashTable struct {
	slots []carSlot
	count int
}

func NewCarHashTable(size int) *CarHashTable {
	return &CarHashTable{slots: make([]carSlot, size)}
}

func (table *CarHashTable) Insert(car domain.Car) bool {
	if float64(table.count+1)/float64(len(table.slots)) > 0.7 {
		table.resize(len(table.slots)*2 + 1)
	}
	index, found := table.findSlot(car.RegNumber)
	if found {
		return false
	}
	table.slots[index] = carSlot{car: &car, state: filledSlot}
	table.count++
	return true
}

func (table *CarHashTable) Update(car domain.Car) bool {
	index, found := table.findSlot(car.RegNumber)
	if !found {
		return false
	}
	table.slots[index].car = &car
	return true
}

func (table *CarHashTable) Delete(regNumber string) bool {
	index, found := table.findSlot(regNumber)
	if !found {
		return false
	}
	table.slots[index] = carSlot{state: deletedSlot}
	table.count--
	return true
}

func (table *CarHashTable) Find(regNumber string) *domain.Car {
	index, found := table.findSlot(regNumber)
	if !found {
		return nil
	}
	return table.slots[index].car
}

func (table *CarHashTable) Clear() {
	for i := range table.slots {
		table.slots[i] = carSlot{}
	}
	table.count = 0
}

func (table *CarHashTable) All() []domain.Car {
	result := make([]domain.Car, 0, table.count)
	for _, slot := range table.slots {
		if slot.state == filledSlot {
			result = append(result, *slot.car)
		}
	}
	return result
}

func (table *CarHashTable) IsEmpty() bool {
	return table.count == 0
}

func (table *CarHashTable) findSlot(key string) (int, bool) {
	firstDeleted := -1
	size := len(table.slots)
	h1 := table.hash1(key)
	h2 := table.hash2(key)
	for i := 0; i < size; i++ {
		index := (h1 + i*h2) % size
		slot := table.slots[index]
		switch slot.state {
		case emptySlot:
			if firstDeleted != -1 {
				return firstDeleted, false
			}
			return index, false
		case deletedSlot:
			if firstDeleted == -1 {
				firstDeleted = index
			}
		case filledSlot:
			if slot.car.RegNumber == key {
				return index, true
			}
		}
	}
	if firstDeleted != -1 {
		return firstDeleted, false
	}
	return 0, false
}

func (table *CarHashTable) resize(newSize int) {
	oldCars := table.All()
	table.slots = make([]carSlot, nextPrime(newSize))
	table.count = 0
	for _, car := range oldCars {
		table.Insert(car)
	}
}

func (table *CarHashTable) hash1(key string) int {
	hash := 0
	for _, r := range key {
		hash = (hash*31 + int(r)) % len(table.slots)
	}
	return hash
}

func (table *CarHashTable) hash2(key string) int {
	hash := 0
	for _, r := range key {
		hash = (hash*17 + int(r)) % (len(table.slots) - 1)
	}
	return hash + 1
}

func nextPrime(n int) int {
	for !isPrime(n) {
		n++
	}
	return n
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}
