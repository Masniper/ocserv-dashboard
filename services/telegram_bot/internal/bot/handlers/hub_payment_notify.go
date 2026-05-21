package handlers

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mmtaee/ocserv-dashboard/common/models"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/telegrampayment"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/bot/cbdata"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/i18n"
)

// SendPaymentMethodPicker notifies the user to choose card or Milli after admin approval.
func (h *Hub) SendPaymentMethodPicker(ctx context.Context, requestID uint) error {
	req, err := h.deps.Repo.RequestByID(ctx, requestID)
	if err != nil || req == nil {
		return fmt.Errorf("request not found")
	}
	if req.Status != models.TelegramRequestStatusAwaitingPayment {
		return fmt.Errorf("request status=%s", req.Status)
	}
	if req.PaymentMethod != "" {
		return nil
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

	text := h.formatChoosePaymentMessage(lang, pkg, req.AdminNote)
	kb := paymentMethodKeyboard(requestID, lang)
	msg := tgbotapi.NewMessage(req.ChatID, text)
	msg.ParseMode = parseModeHTML
	msg.DisableWebPagePreview = true
	msg.ReplyMarkup = kb
	sent, err := h.deps.API.Send(msg)
	if err != nil {
		return err
	}
	return h.deps.Repo.SetAwaitingPaymentMessageID(ctx, requestID, int64(sent.MessageID))
}

// TryRemindPaymentMethod re-sends the picker when the user messages before choosing a method.
func (h *Hub) TryRemindPaymentMethod(ctx context.Context, chatID int64, lang string) bool {
	req, err := h.deps.Repo.PendingByChat(ctx, chatID)
	if err != nil || req == nil {
		return false
	}
	if req.Status != models.TelegramRequestStatusAwaitingPayment || req.PaymentMethod != "" {
		return false
	}
	if req.AwaitingPaymentMessageID != nil && *req.AwaitingPaymentMessageID > 0 {
		h.send(chatID, i18n.T(lang, i18n.PaymentChooseFirst))
		return true
	}
	if err := h.SendPaymentMethodPicker(ctx, req.ID); err != nil {
		logger.Warn("telegram_bot: remind payment picker #%d: %v", req.ID, err)
		h.send(chatID, i18n.T(lang, i18n.PaymentChooseFirst))
	}
	return true
}

func paymentMethodKeyboard(requestID uint, lang string) tgbotapi.InlineKeyboardMarkup {
	id := strconv.FormatUint(uint64(requestID), 10)
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnPayCard), cbdata.PaymentMethodCard+id),
			tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnPayMilli), cbdata.PaymentMethodMilli+id),
		),
	)
}

func (h *Hub) formatChoosePaymentMessage(lang string, pkg *models.TelegramPackage, adminNote string) string {
	var b strings.Builder
	b.WriteString(i18n.T(lang, i18n.PaymentApprovedIntro))
	if pkg != nil {
		b.WriteString(i18n.T(lang, i18n.PkgSummaryPlanLine,
			htmlEscape(pkg.Title), pkg.Days, pkg.TrafficSizeGB))
		cardPrice := strings.TrimSpace(pkg.PriceText)
		if cardPrice == "" {
			cardPrice = i18n.T(lang, i18n.PkgPricePlaceholder)
		}
		b.WriteString(i18n.T(lang, i18n.PkgPriceCardLine, htmlEscape(cardPrice)))
		milliPrice := strings.TrimSpace(pkg.MilliPriceText)
		if milliPrice == "" {
			milliPrice = cardPrice
		}
		bonus := telegrampayment.MilliBonusGB(pkg.TrafficSizeGB)
		totalGB := pkg.TrafficSizeGB + bonus
		b.WriteString(i18n.T(lang, i18n.PkgPriceMilliLine,
			htmlEscape(milliPrice), bonus, totalGB))
	}
	if note := strings.TrimSpace(adminNote); note != "" {
		b.WriteString(i18n.T(lang, i18n.PaymentAdminReply, htmlEscape(note)))
	}
	b.WriteString(i18n.T(lang, i18n.PaymentChoosePrompt))
	return b.String()
}
