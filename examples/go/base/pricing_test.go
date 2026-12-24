package pricing

import "testing"

func TestShipping(t *testing.T) {
	if Shipping(50) < 0 {
		t.Fatal("negative shipping")
	}
}
