package checkout

type Coupon struct {
    Code       string
    PercentOff int
}

var catalog = map[string]*Coupon{
    "SAVE10": {Code: "SAVE10", PercentOff: 10},
    "SAVE20": {Code: "SAVE20", PercentOff: 20},
}

// LookupCoupon returns the coupon for code, or nil if unknown.
func LookupCoupon(code string) *Coupon {
    if code == "" {
        return nil
    }
    return catalog[code]
}

// ApplyDiscount calculates the discounted total in cents for an optional coupon code.
func ApplyDiscount(subtotalCents int, couponCode string) int {
    if couponCode == "" {
        return subtotalCents
    }
    c := LookupCoupon(couponCode)
    if c == nil {
        // Unknown coupon, no discount applied.
        return subtotalCents
    }
    discount := (subtotalCents * c.PercentOff) / 100
    return subtotalCents - discount
}
