package checkout

import "testing"

// TestRepro_UnknownCoupon ensures ApplyDiscount does not panic when an unknown coupon code is supplied.
func TestRepro_UnknownCoupon(t *testing.T) {
    subtotal := 1000
    coupon := "UNKNOWN"
    got := ApplyDiscount(subtotal, coupon)
    if got != subtotal {
        t.Fatalf("expected %d, got %d for unknown coupon", subtotal, got)
    }
}
