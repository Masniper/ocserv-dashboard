package telegrampayment

import "github.com/mmtaee/ocserv-dashboard/common/models"

// MilliBonusGB returns extra quota (GB) when the customer pays via Milli Gold.
// Packages up to 2 GB get +1 GB; 3 GB and above get +2 GB (capped at +2).
func MilliBonusGB(packageTrafficGB int) int {
	if packageTrafficGB >= 3 {
		return 2
	}
	return 1
}

// EffectiveTrafficGB returns package quota plus Milli bonus when applicable.
func EffectiveTrafficGB(packageTrafficGB int, paymentMethod string) int {
	traffic := packageTrafficGB
	if paymentMethod == models.TelegramPaymentMethodMilli {
		traffic += MilliBonusGB(packageTrafficGB)
	}
	return traffic
}
