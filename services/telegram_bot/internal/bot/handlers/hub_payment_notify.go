package handlers

import (
	"context"
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mmtaee/ocserv-dashboard/common/models"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/telegrampayment"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/i18n"
)

// SendCardPaymentInstructions notifies the user with card details after admin approval.
func (h *Hub) SendCardPaymentInstructions(ctx context.Context, requestID uint) error {
	req, err := h.deps.Repo.RequestByID(ctx, requestID)
	if err != nil || req == nil {
		return fmt.Errorf("request not found")
	}
	if req.Status != models.TelegramRequestStatusAwaitingPayment {
		return fmt.Errorf("request status=%s", req.Status)
	}
	if req.AwaitingPaymentMessageID != nil && *req.AwaitingPaymentMessageID > 0 {
		return nil
	}

	settings, err := h.deps.Repo.Settings(ctx)
	if err != nil || settings == nil || !settings.Enabled {
		return fmt.Errorf("telegram bot disabled or settings missing")
	}

	lang := h.LanguageFor(ctx, req.ChatID)
	var pkg *models.TelegramPackage
	if req.PackageID != nil && *req.PackageID > 0 {
		pkg, _ = h.deps.Repo.PackageByID(ctx, *req.PackageID)
	}

	text := h.formatCardPaymentMessage(lang, settings, pkg, req.AdminNote)
	msg := tgbotapi.NewMessage(req.ChatID, text)
	msg.ParseMode = parseModeHTML
	msg.DisableWebPagePreview = true
	sent, err := h.deps.API.Send(msg)
	if err != nil {
		return err
	}
	return h.deps.Repo.SetAwaitingPaymentMessageID(ctx, requestID, int64(sent.MessageID))
}

func (h *Hub) formatCardPaymentMessage(lang string, settings *models.TelegramSettings, pkg *models.TelegramPackage, adminNote string) string {
	var b strings.Builder
	b.WriteString(i18n.T(lang, i18n.PaymentApprovedIntro))
	if pkg != nil {
		b.WriteString(i18n.T(lang, i18n.PkgSummaryPlanLine,
			htmlEscape(pkg.Title), pkg.Days, pkg.TrafficSizeGB))
		price := telegrampayment.FormatPackagePrice(pkg.PriceText, pkg.DiscountPriceText)
		if price == "" {
			price = i18n.T(lang, i18n.PkgPricePlaceholder)
		}
		b.WriteString(i18n.T(lang, i18n.PkgPriceLine, htmlEscape(price)))
	}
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
		b.WriteString(i18n.T(lang, i18n.PaymentCardLine, htmlEscape(cardNum), htmlEscape(holder)))
	} else {
		b.WriteString(i18n.T(lang, i18n.PaymentCardMissing))
	}
	if note := strings.TrimSpace(adminNote); note != "" {
		b.WriteString(i18n.T(lang, i18n.PaymentAdminReply, htmlEscape(note)))
	}
	b.WriteString(i18n.T(lang, i18n.PaymentReceiptLine))
	return b.String()
}
