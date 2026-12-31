package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon(t *testing.T) {
    // Using an unknown coupon code should not cause a panic and should return the original subtotal.
    const subtotal = 1234
    if got := ApplyDiscount(subtotal, "UNKNOWN"); got != subtotal {
        t.Fatalf("unknown coupon: want %d, got %d", subtotal, got)
    }
}
