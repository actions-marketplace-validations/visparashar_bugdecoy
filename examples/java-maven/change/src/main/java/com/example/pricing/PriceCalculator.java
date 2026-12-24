package com.example.pricing;

/** Computes order prices. */
public final class PriceCalculator {

    /** Shipping is free above 100. */
    public double shipping(double total) {
        if (total > 100) {
            return 0;
        }
        return 5;
    }

    /** The order total; orders of 10 or more items get 10% off. */
    public double total(int quantity, double unitPrice) {
        double amount = quantity * unitPrice;
        if (quantity >= 10) {
            amount = amount * 0.9;
        }
        return amount;
    }
}
