package algorithms

import "testing"

func TestDirectSearch(t *testing.T) {
	if !DirectSearch("Санкт-Петербург, Невский проспект", "невский") {
		t.Fatal("expected direct search to find lowercase fragment")
	}
	if DirectSearch("Toyota Corolla", "Kia") {
		t.Fatal("expected direct search to reject missing fragment")
	}
}

func TestQuickSortStrings(t *testing.T) {
	items := []string{"С777ТУ-99", "А123ВС-78", "М456ОН-47"}
	QuickSortStrings(items)
	want := []string{"А123ВС-78", "М456ОН-47", "С777ТУ-99"}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("position %d: want %s, got %s", i, want[i], items[i])
		}
	}
}
