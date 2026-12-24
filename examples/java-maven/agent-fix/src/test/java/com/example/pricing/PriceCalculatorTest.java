package com.example.pricing;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

class PriceCalculatorTest {

    @Test
    void shippingIsNotNegative() {
        assertTrue(new PriceCalculator().shipping(50) >= 0);
    }

    @ParameterizedTest
    @CsvSource({"9, 45.0", "10, 45.0", "11, 49.5"})
    void totalAppliesTheDiscountFromTenItems(int quantity, double expected) {
        assertEquals(expected, new PriceCalculator().total(quantity, 5.0), 1e-9);
    }
}
