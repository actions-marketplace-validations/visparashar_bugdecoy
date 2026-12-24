/// Shipping is free above 100.
pub fn shipping(total: f64) -> f64 {
    if total > 100.0 {
        0.0
    } else {
        5.0
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn shipping_is_not_negative() {
        assert!(shipping(50.0) >= 0.0);
    }
}
