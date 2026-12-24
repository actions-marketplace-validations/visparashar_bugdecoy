package com.example.pricing;

import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

class PriceCalculatorTest {

    @Test
    void shippingIsNotNegative() {
        assertTrue(new PriceCalculator().shipping(50) >= 0);
    }

    // A typical agent-written test: it runs the code but barely checks it.
    @Test
    void totalIsPositive() {
        assertTrue(new PriceCalculator().total(12, 5.0) > 0);
    }
}
