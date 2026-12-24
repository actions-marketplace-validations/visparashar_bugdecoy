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
}
