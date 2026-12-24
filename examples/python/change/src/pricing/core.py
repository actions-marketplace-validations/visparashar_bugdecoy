def shipping(total):
    """Shipping is free above 100."""
    if total > 100:
        return 0
    return 5


def total(quantity, unit_price):
    """The order total; orders of 10 or more items get 10% off."""
    amount = quantity * unit_price
    if quantity >= 10:
        amount = amount * 0.9
    return amount
