from pricing.core import shipping, total


def test_shipping():
    assert shipping(50) >= 0


# A typical agent-written test: it runs the code but barely checks it.
def test_total():
    assert total(12, 5) > 0
