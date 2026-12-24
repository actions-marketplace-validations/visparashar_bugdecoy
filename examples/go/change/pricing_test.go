package pricing

import "testing"

func TestShipping(t *testing.T) {
	if Shipping(50) < 0 {
		t.Fatal("negative shipping")
	}
}

// A typical agent-written test: it runs the code but barely checks it.
func TestTotal(t *testing.T) {
	if Total(12, 5) <= 0 {
		t.Fatal("expected a positive total")
	}
}
