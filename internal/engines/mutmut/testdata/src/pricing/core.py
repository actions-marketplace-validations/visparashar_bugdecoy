def shipping(total):
    if total > 100:
        return 0
    return 5


def total(quantity, unit_price):
    amount = quantity * unit_price
    if quantity >= 10:
        amount = amount * 0.9
    return amount
