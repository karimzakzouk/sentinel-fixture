package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon(t *testing.T) {
    if got := ApplyDiscount(1000, "UNKNOWN"); got != 1000 {
        t.Fatalf("unknown coupon: want 1000, got %d", got)
    }
}
