// Package pricing computes order prices.
package pricing

// Shipping is free above 100.
func Shipping(total float64) float64 {
	if total > 100 {
		return 0
	}
	return 5
}
