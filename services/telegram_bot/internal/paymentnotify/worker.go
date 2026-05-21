package paymentnotify

import (
	"context"
	"time"

	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/repository"
)

const pollInterval = 2 * time.Second

// Picker sends the payment-method choice UI for a request awaiting payment.
type Picker interface {
	SendPaymentMethodPicker(ctx context.Context, requestID uint) error
}

// Run polls for approved requests that still need the payment-method picker
// and delivers it through the live bot (inline buttons require the bot client).
func Run(ctx context.Context, picker Picker, repo *repository.Repository) {
	if picker == nil || repo == nil {
		return
	}
	tick := time.NewTicker(pollInterval)
	defer tick.Stop()

	flush := func() {
		reqs, err := repo.ListAwaitingPaymentUnnotified(ctx, 20)
		if err != nil {
			logger.Warn("telegram_bot: list awaiting payment unnotified: %v", err)
			return
		}
		for _, req := range reqs {
			if err := picker.SendPaymentMethodPicker(ctx, req.ID); err != nil {
				logger.Warn("telegram_bot: payment picker request #%d: %v", req.ID, err)
			}
		}
	}

	flush()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			flush()
		}
	}
}
