package pricing

import "testing"

func TestShipping(t *testing.T) {
	if Shipping(50) < 0 {
		t.Fatal("negative shipping")
	}
}

func TestTotal(t *testing.T) {
	tests := []struct {
		quantity int
		price    float64
		want     float64
	}{
		{9, 5, 45},    // just below the discount
		{10, 5, 45},   // exactly at the boundary: 50 * 0.9
		{11, 5, 49.5}, // above the boundary
	}
	for _, tt := range tests {
		if got := Total(tt.quantity, tt.price); got != tt.want {
			t.Errorf("Total(%d, %v) = %v, want %v", tt.quantity, tt.price, got, tt.want)
		}
	}
}
