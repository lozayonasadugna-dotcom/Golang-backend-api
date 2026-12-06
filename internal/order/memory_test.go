package order

import (
	"testing"

	"addis-eats-api/internal/menu"
)

func TestPageScopesOrdersByUserCourierAndStatus(t *testing.T) {
	store := NewMemoryStore()
	orders := []Order{
		NewForUser("customer-1", "Bole", "0911223344", []menu.Dish{{ID: "d1", PriceSantim: 12000}}),
		NewForUser("customer-2", "Bole", "0911223344", []menu.Dish{{ID: "d1", PriceSantim: 12000}}),
		NewForUser("customer-3", "Bole", "0911223344", []menu.Dish{{ID: "d1", PriceSantim: 12000}}),
	}
	orders[1].CourierID = "courier-1"
	orders[2].CourierID = "courier-2"
	orders[2].Status = StatusAccepted.String()

	for i := range orders {
		if _, err := orders[i].ComputeTotal(); err != nil {
			t.Fatalf("compute total for order %d: %v", i, err)
		}
		if err := store.Create(&orders[i]); err != nil {
			t.Fatalf("create order %d: %v", i, err)
		}
	}

	tests := []struct {
		name   string
		filter Filter
		want   int
	}{
		{name: "customer", filter: Filter{UserID: "customer-2"}, want: 1},
		{name: "courier includes unassigned orders", filter: Filter{CourierID: "courier-1"}, want: 2},
		{name: "status", filter: Filter{Status: StatusAccepted.String()}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total, err := store.Page(tt.filter, 1, 20)
			if err != nil {
				t.Fatalf("Page() error = %v", err)
			}
			if len(got) != tt.want || total != tt.want {
				t.Errorf("Page() returned %d rows, total %d; want %d", len(got), total, tt.want)
			}
		})
	}
}
