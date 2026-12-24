def shipping(total):
    """Shipping is free above 100."""
    if total > 100:
        return 0
    return 5
