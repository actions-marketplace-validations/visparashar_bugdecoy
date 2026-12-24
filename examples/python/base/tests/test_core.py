from pricing.core import shipping


def test_shipping():
    assert shipping(50) >= 0
