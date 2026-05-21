package handlers

import (
	"context"
	"fmt"
	"strings"

	"github.com/mmtaee/ocserv-dashboard/common/models"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/telegrampayment"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/i18n"
)

// HandlePaymentMethod records the user's payment choice and sends card or Milli instructions.
func (h *Hub) HandlePaymentMethod(ctx context.Context, chatID int64, lang string, reqID uint, method string) string {
	if reqID == 0 {
		return ""
	}
	req, err := h.deps.Repo.RequestByID(ctx, reqID)
	if err != nil || req == nil {
		return i18n.T(lang, i18n.PaymentInvalidRequest)
	}
	if req.ChatID != chatID {
		return i18n.T(lang, i18n.PaymentInvalidRequest)
	}
	if req.Status != models.TelegramRequestStatusAwaitingPayment {
		return i18n.T(lang, i18n.PaymentInvalidRequest)
	}
	if req.PaymentMethod != "" && req.PaymentMethod != method {
		return i18n.T(lang, i18n.PaymentAlreadyChosen)
	}

	settings, err := h.deps.Repo.Settings(ctx)
	if err != nil {
		return i18n.T(lang, i18n.PaymentInvalidRequest)
	}

	var pkg *models.TelegramPackage
	if req.PackageID != nil && *req.PackageID > 0 {
		pkg, _ = h.deps.Repo.PackageByID(ctx, *req.PackageID)
	}

	if req.AwaitingPaymentMessageID != nil && *req.AwaitingPaymentMessageID > 0 {
		h.deleteMessage(chatID, int(*req.AwaitingPaymentMessageID))
		_ = h.deps.Repo.ClearAwaitingPaymentMessageID(ctx, reqID)
	}

	msg := h.formatPaymentInstructions(lang, settings, method, pkg, req.AdminNote)
	msgID := h.sendHTMLReturnID(chatID, msg)
	if msgID <= 0 {
		logger.Warn("telegram_bot: payment instructions send failed chat=%d req=%d method=%s", chatID, reqID, method)
		return i18n.T(lang, i18n.PaymentSendFailed)
	}
	if err := h.deps.Repo.SetPaymentMethod(ctx, reqID, method); err != nil {
		logger.Warn("telegram_bot: set payment method: %v", err)
		return i18n.T(lang, i18n.PaymentInvalidRequest)
	}
	_ = h.deps.Repo.SetAwaitingPaymentMessageID(ctx, reqID, msgID)
	return "✓"
}

func (h *Hub) formatPaymentInstructions(lang string, settings *models.TelegramSettings, method string, pkg *models.TelegramPackage, adminNote string) string {
	var b strings.Builder
	if method == models.TelegramPaymentMethodMilli {
		b.WriteString(i18n.T(lang, i18n.PaymentMilliTitle))
		if pkg != nil {
			bonus := telegrampayment.MilliBonusGB(pkg.TrafficSizeGB)
			b.WriteString(i18n.T(lang, i18n.PaymentMilliBonus, bonus))
		}
		account := ""
		holder := ""
		tutorial := "https://t.me/MasniperVpnChannel/25"
		if settings != nil {
			account = strings.TrimSpace(settings.MilliAccount)
			holder = strings.TrimSpace(settings.MilliHolder)
			if u := strings.TrimSpace(settings.MilliTutorialURL); u != "" {
				tutorial = u
			}
		}
		if account != "" {
			displayAccount := telegrampayment.FormatMilliAccount(account)
			b.WriteString(i18n.T(lang, i18n.PaymentMilliAccount, paymentHTMLEsc(displayAccount)))
		}
		if holder != "" {
			b.WriteString(i18n.T(lang, i18n.PaymentMilliHolder, paymentHTMLEsc(holder)))
		}
		if account == "" && holder == "" {
			b.WriteString(i18n.T(lang, i18n.PaymentMilliMissing))
		}
		linkLabel := i18n.T(lang, i18n.PaymentMilliTutorialLink)
		link := fmt.Sprintf(`<a href="%s">%s</a>`, paymentHTMLEsc(tutorial), paymentHTMLEsc(linkLabel))
		b.WriteString(i18n.T(lang, i18n.PaymentMilliTutorial, link))
	} else {
		b.WriteString(i18n.T(lang, i18n.PaymentCardTitle))
		cardNum := ""
		cardHold := ""
		if settings != nil {
			cardNum = strings.TrimSpace(settings.CardNumber)
			cardHold = strings.TrimSpace(settings.CardHolder)
		}
		if cardNum != "" {
			holder := cardHold
			if holder == "" {
				holder = "—"
			}
			b.WriteString(i18n.T(lang, i18n.PaymentCardLine, paymentHTMLEsc(cardNum), paymentHTMLEsc(holder)))
		} else {
			b.WriteString(i18n.T(lang, i18n.PaymentCardMissing))
		}
	}
	if strings.TrimSpace(adminNote) != "" {
		b.WriteString(i18n.T(lang, i18n.PaymentAdminReply, paymentHTMLEsc(strings.TrimSpace(adminNote))))
	}
	b.WriteString(i18n.T(lang, i18n.PaymentReceiptLine))
	return b.String()
}

func paymentHTMLEsc(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}
