package ds

import (
	"car_rental_course/internal/domain"
	"testing"
)

func TestClientAVLInsertFindDelete(t *testing.T) {
	var tree ClientAVL
	if !tree.Insert(domain.Client{LicenseNumber: "78 АВ 123456", FullName: "Иванов Сергей Петрович"}) {
		t.Fatal("expected client insert")
	}
	if !tree.Insert(domain.Client{LicenseNumber: "47 ЕК 654321", FullName: "Петрова Анна Игоревна"}) {
		t.Fatal("expected second client insert")
	}
	if tree.Find("78 АВ 123456") == nil {
		t.Fatal("expected to find inserted client")
	}
	if !tree.Delete("78 АВ 123456") {
		t.Fatal("expected to delete inserted client")
	}
	if tree.Find("78 АВ 123456") != nil {
		t.Fatal("expected client to be deleted")
	}
}

func TestCarHashTableDoubleHashingFlow(t *testing.T) {
	table := NewCarHashTable(5)
	cars := []domain.Car{
		{RegNumber: "А123ВС-78", Brand: "Toyota", Available: true},
		{RegNumber: "М456ОН-47", Brand: "Kia", Available: true},
		{RegNumber: "С777ТУ-99", Brand: "Hyundai", Available: true},
	}
	for _, car := range cars {
		if !table.Insert(car) {
			t.Fatalf("expected insert for %s", car.RegNumber)
		}
	}
	if table.Find("М456ОН-47") == nil {
		t.Fatal("expected to find car")
	}
	if !table.Delete("М456ОН-47") {
		t.Fatal("expected delete")
	}
	if table.Find("М456ОН-47") != nil {
		t.Fatal("expected deleted car to be absent")
	}
	if !table.Insert(domain.Car{RegNumber: "О111КК-78", Brand: "Lada", Available: true}) {
		t.Fatal("expected insert after tombstone")
	}
}
