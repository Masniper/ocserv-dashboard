package paymentnotify

import (
	"context"
	"time"

	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/repository"
)

const pollInterval = 2 * time.Second

// CardNotifier sends card payment instructions after admin approval.
type CardNotifier interface {
	SendCardPaymentInstructions(ctx context.Context, requestID uint) error
}

// Run polls for approved requests that still need the card payment message.
func Run(ctx context.Context, notifier CardNotifier, repo *repository.Repository) {
	if notifier == nil || repo == nil {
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
			if err := notifier.SendCardPaymentInstructions(ctx, req.ID); err != nil {
				logger.Warn("telegram_bot: card payment notify #%d: %v", req.ID, err)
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
