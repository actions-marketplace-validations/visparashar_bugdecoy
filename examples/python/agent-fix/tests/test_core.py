import pytest

from pricing.core import shipping, total


def test_shipping():
    assert shipping(50) >= 0


@pytest.mark.parametrize(
    ("quantity", "expected"),
    [(9, 45), (10, 45), (11, 49.5)],
)
def test_total_applies_the_discount_from_ten_items(quantity, expected):
    assert total(quantity, 5) == pytest.approx(expected)
