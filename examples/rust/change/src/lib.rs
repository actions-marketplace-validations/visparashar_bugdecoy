/// Shipping is free above 100.
pub fn shipping(total: f64) -> f64 {
    if total > 100.0 {
        0.0
    } else {
        5.0
    }
}

/// The order total; orders of 10 or more items get 10% off.
pub fn total(quantity: u32, unit_price: f64) -> f64 {
    let mut total = quantity as f64 * unit_price;
    if quantity >= 10 {
        total *= 0.9;
    }
    total
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn shipping_is_not_negative() {
        assert!(shipping(50.0) >= 0.0);
    }

    // A typical agent-written test: it runs the code but barely checks it.
    #[test]
    fn total_is_positive() {
        assert!(total(12, 5.0) > 0.0);
    }
}
