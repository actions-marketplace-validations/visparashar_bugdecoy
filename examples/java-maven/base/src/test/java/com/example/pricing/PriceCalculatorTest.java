package com.example.pricing;

import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

class PriceCalculatorTest {

    @Test
    void shippingIsNotNegative() {
        assertTrue(new PriceCalculator().shipping(50) >= 0);
    }
}
