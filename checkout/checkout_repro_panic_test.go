package checkout

import "testing"

func TestApplyDiscount_PanicOnUnknownCoupon(t *testing.T) {
	// The bug triggers a panic nil pointer dereference when coupon code is unknown.
	// This test triggers the fault by providing unknown coupon code which yields nil from LookupCoupon.
	// This will cause panic: runtime error: invalid memory address or nil pointer dereference
	// We DO NOT recover here to confirm bug reproduces.
	ApplyDiscount(1000, "UNKNOWN")
}
