package insight

import "testing"

func TestCost(t *testing.T) {
	if (Price{2, 1, 4}).Estimate(100, 80, 15) != 0.00018 {
		t.Fatal("cache charged twice")
	}
}
