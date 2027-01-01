package checkout

import "testing"

func TestApplyDiscount_PanicOnUnknownCoupon(t *testing.T) {
	// This triggers the panic due to nil pointer dereference on unknown coupon code
	ApplyDiscount(1000, "UNKNOWN")
}
