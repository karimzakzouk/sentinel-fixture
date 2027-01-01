package checkout

import "testing"

func TestApplyDiscount_PanicOnUnknownCoupon(t *testing.T) {
	// The bug is a nil pointer dereference panic when an unknown coupon code is passed.
	// "UNKNOWN" is not in the catalog, so this triggers the panic.
	_ = ApplyDiscount(1000, "UNKNOWN")
}