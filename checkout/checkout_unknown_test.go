package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon(t *testing.T) {
    // unknown coupon should not cause panic and return original subtotal
    if got := ApplyDiscount(1000, "UNKNOWN"); got != 1000 {
        t.Fatalf("UNKNOWN: want 1000, got %d", got)
    }
}
