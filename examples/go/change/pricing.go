// Package pricing computes order prices.
package pricing

// Shipping is free above 100.
func Shipping(total float64) float64 {
	if total > 100 {
		return 0
	}
	return 5
}

// Total is the order total; orders of 10 or more items get 10% off.
func Total(quantity int, unitPrice float64) float64 {
	total := float64(quantity) * unitPrice
	if quantity >= 10 {
		total = total * 0.9
	}
	return total
}
