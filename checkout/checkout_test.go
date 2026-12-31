package checkout

import "testing"

func TestApplyDiscount_ValidCoupons(t *testing.T) {
	if got := ApplyDiscount(1000, ""); got != 1000 {
		t.Fatalf("empty coupon: want 1000, got %d", got)
	}
	if got := ApplyDiscount(1000, "SAVE10"); got != 900 {
		t.Fatalf("SAVE10: want 900, got %d", got)
	}
	if got := ApplyDiscount(1000, "SAVE20"); got != 800 {
		t.Fatalf("SAVE20: want 800, got %d", got)
	}
}
