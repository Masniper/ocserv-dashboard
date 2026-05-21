package handlers

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/bot/cbdata"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/i18n"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/repository"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/session"
)

const broadcastPickerPageSize = 8

func (h *Hub) StartAdminBroadcast(ctx context.Context, chatID int64, lang string, srcMsgID int) {
	h.deps.Sessions.Reset(chatID)
	kb := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnBroadcastAll), cbdata.AdminBroadcastAll),
			tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnBroadcastSelect), cbdata.AdminBroadcastPick),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnBack), cbdata.AdminMenu),
		),
	)
	h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastMenu), &kb)
}

func (h *Hub) StartBroadcastAll(ctx context.Context, chatID int64, lang string, srcMsgID int) {
	recipients, err := h.deps.Repo.BroadcastRecipients(ctx)
	if err != nil || len(recipients) == 0 {
		h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastNoUsers), backToAdminKeyboard(lang, ""))
		return
	}
	targets := make([]int64, 0, len(recipients))
	for _, r := range recipients {
		targets = append(targets, r.ChatID)
	}
	h.deps.Sessions.Set(chatID, &session.Session{
		State:                  session.WaitingBroadcastMessage,
		BufferBroadcastTargets: targets,
	})
	body := i18n.T(lang, i18n.AdminBroadcastAskMessage) + "\n\n" + renderBroadcastTargetsSummary(lang, recipients, nil)
	h.respond(chatID, srcMsgID, body, backToAdminKeyboard(lang, ""))
}

func (h *Hub) StartBroadcastSelect(ctx context.Context, chatID int64, lang string, srcMsgID int) {
	recipients, err := h.deps.Repo.BroadcastRecipients(ctx)
	if err != nil || len(recipients) == 0 {
		h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastNoUsers), backToAdminKeyboard(lang, ""))
		return
	}
	h.deps.Sessions.Set(chatID, &session.Session{
		State:                  session.BroadcastSelecting,
		BufferBroadcastTargets: nil,
		BufferBroadcastPage:    0,
	})
	h.showBroadcastPicker(ctx, chatID, lang, srcMsgID, recipients)
}

func (h *Hub) showBroadcastPicker(ctx context.Context, chatID int64, lang string, srcMsgID int, recipients []repository.BroadcastRecipient) {
	sess := h.deps.Sessions.Get(chatID)
	page := sess.BufferBroadcastPage
	if page < 0 {
		page = 0
	}
	selected := make(map[int64]bool)
	for _, id := range sess.BufferBroadcastTargets {
		selected[id] = true
	}

	start := page * broadcastPickerPageSize
	if start >= len(recipients) {
		page = 0
		start = 0
		sess.BufferBroadcastPage = 0
		h.deps.Sessions.Set(chatID, sess)
	}
	end := start + broadcastPickerPageSize
	if end > len(recipients) {
		end = len(recipients)
	}
	pageItems := recipients[start:end]

	rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(pageItems)+4)
	for _, rec := range pageItems {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				broadcastButtonLabel(rec, selected[rec.ChatID]),
				cbdata.AdminBroadcastToggle+strconv.FormatInt(rec.ChatID, 10),
			),
		))
	}
	nav := []tgbotapi.InlineKeyboardButton{}
	if page > 0 {
		nav = append(nav, tgbotapi.NewInlineKeyboardButtonData(
			i18n.T(lang, i18n.BtnBroadcastPrev),
			cbdata.AdminBroadcastPage+strconv.Itoa(page-1),
		))
	}
	if end < len(recipients) {
		nav = append(nav, tgbotapi.NewInlineKeyboardButtonData(
			i18n.T(lang, i18n.BtnBroadcastNext),
			cbdata.AdminBroadcastPage+strconv.Itoa(page+1),
		))
	}
	if len(nav) > 0 {
		rows = append(rows, nav)
	}
	if len(selected) > 0 {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				i18n.T(lang, i18n.BtnBroadcastDone, len(selected)),
				cbdata.AdminBroadcastDone,
			),
		))
	}
	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnBack), cbdata.AdminBroadcast),
	))
	kb := tgbotapi.NewInlineKeyboardMarkup(rows...)

	body := i18n.T(lang, i18n.AdminBroadcastSelectHint) + "\n\n" +
		renderBroadcastTargetsSummary(lang, recipients, selected)
	if len(recipients) > broadcastPickerPageSize {
		body += "\n\n" + i18n.T(lang, i18n.AdminBroadcastPageInfo, page+1, (len(recipients)+broadcastPickerPageSize-1)/broadcastPickerPageSize)
	}
	h.respond(chatID, srcMsgID, body, &kb)
}

func (h *Hub) SetBroadcastPage(ctx context.Context, chatID int64, page int, srcMsgID int) {
	sess := h.deps.Sessions.Get(chatID)
	if sess.State != session.BroadcastSelecting {
		return
	}
	sess.BufferBroadcastPage = page
	h.deps.Sessions.Set(chatID, sess)
	recipients, _ := h.deps.Repo.BroadcastRecipients(ctx)
	h.showBroadcastPicker(ctx, chatID, h.LanguageFor(ctx, chatID), srcMsgID, recipients)
}

func (h *Hub) ToggleBroadcastTarget(ctx context.Context, chatID int64, targetChatID int64, srcMsgID int) {
	lang := h.LanguageFor(ctx, chatID)
	sess := h.deps.Sessions.Get(chatID)
	if sess.State != session.BroadcastSelecting {
		h.SendAdminMenu(ctx, chatID, lang, srcMsgID)
		return
	}
	found := false
	for i, id := range sess.BufferBroadcastTargets {
		if id == targetChatID {
			sess.BufferBroadcastTargets = append(sess.BufferBroadcastTargets[:i], sess.BufferBroadcastTargets[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		sess.BufferBroadcastTargets = append(sess.BufferBroadcastTargets, targetChatID)
	}
	h.deps.Sessions.Set(chatID, sess)
	recipients, _ := h.deps.Repo.BroadcastRecipients(ctx)
	h.showBroadcastPicker(ctx, chatID, lang, srcMsgID, recipients)
}

func (h *Hub) FinishBroadcastSelection(ctx context.Context, chatID int64, lang string, srcMsgID int) {
	sess := h.deps.Sessions.Get(chatID)
	if len(sess.BufferBroadcastTargets) == 0 {
		h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastSelectEmpty), nil)
		return
	}
	recipients, _ := h.deps.Repo.BroadcastRecipients(ctx)
	selectedSet := make(map[int64]bool)
	for _, id := range sess.BufferBroadcastTargets {
		selectedSet[id] = true
	}
	sess.State = session.WaitingBroadcastMessage
	h.deps.Sessions.Set(chatID, sess)
	body := i18n.T(lang, i18n.AdminBroadcastAskMessage) + "\n\n" +
		renderBroadcastTargetsSummary(lang, recipients, selectedSet)
	h.respond(chatID, srcMsgID, body, backToAdminKeyboard(lang, ""))
}

func (h *Hub) HandleBroadcastMessage(ctx context.Context, chatID int64, text, lang string) {
	sess := h.deps.Sessions.Get(chatID)
	if len(sess.BufferBroadcastTargets) == 0 {
		h.deps.Sessions.Reset(chatID)
		h.SendAdminMenu(ctx, chatID, lang, 0)
		return
	}
	recipients, _ := h.deps.Repo.BroadcastRecipients(ctx)
	selectedSet := make(map[int64]bool)
	for _, id := range sess.BufferBroadcastTargets {
		selectedSet[id] = true
	}
	sess.BufferBroadcastText = text
	sess.State = session.WaitingBroadcastConfirm
	h.deps.Sessions.Set(chatID, sess)
	preview := i18n.T(lang, i18n.AdminBroadcastPreview,
		len(sess.BufferBroadcastTargets),
		htmlEscape(truncateBroadcast(text, 200)),
	) + "\n\n" + renderBroadcastTargetsSummary(lang, recipients, selectedSet)
	kb := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnBroadcastSend), cbdata.AdminBroadcastSend),
			tgbotapi.NewInlineKeyboardButtonData(i18n.T(lang, i18n.BtnCancel), cbdata.AdminBroadcastCancel),
		),
	)
	h.sendKB(chatID, preview, kb)
}

func (h *Hub) ExecuteBroadcast(ctx context.Context, chatID int64, lang string, srcMsgID int) {
	sess := h.deps.Sessions.Get(chatID)
	if sess.State != session.WaitingBroadcastConfirm || sess.BufferBroadcastText == "" {
		h.deps.Sessions.Reset(chatID)
		h.SendAdminMenu(ctx, chatID, lang, srcMsgID)
		return
	}
	sent, failed := 0, 0
	for _, target := range sess.BufferBroadcastTargets {
		if err := h.sendBroadcastTo(target, sess.BufferBroadcastText); err != nil {
			failed++
			logger.Warn("telegram_bot: broadcast to %d failed: %v", target, err)
		} else {
			sent++
		}
	}
	h.deps.Sessions.Reset(chatID)
	text := i18n.T(lang, i18n.AdminBroadcastDone, sent, failed)
	h.respond(chatID, srcMsgID, text, backToAdminKeyboard(lang, ""))
}

func (h *Hub) sendBroadcastTo(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = parseModeHTML
	msg.DisableWebPagePreview = true
	_, err := h.deps.API.Send(msg)
	return err
}

func broadcastButtonLabel(rec repository.BroadcastRecipient, selected bool) string {
	prefix := "☐ "
	if selected {
		prefix = "☑ "
	}
	names := append([]string(nil), rec.VPNUsernames...)
	vpn := strings.Join(names, ", ")
	if vpn == "" {
		return truncateUTF8Bytes(prefix+rec.TelegramLabel, 64)
	}
	line := prefix + rec.TelegramLabel + " · " + vpn
	for len(line) > 64 && len(names) > 0 {
		names = names[:len(names)-1]
		vpn = strings.Join(names, ", ")
		if len(names) > 0 {
			vpn += "…"
		}
		line = prefix + rec.TelegramLabel + " · " + vpn
	}
	if len(line) > 64 {
		line = prefix + rec.TelegramLabel
	}
	return truncateUTF8Bytes(line, 64)
}

func renderBroadcastTargetsSummary(lang string, recipients []repository.BroadcastRecipient, selected map[int64]bool) string {
	var b strings.Builder
	shown := 0
	const maxLines = 25
	for _, rec := range recipients {
		if selected != nil && !selected[rec.ChatID] {
			continue
		}
		if selected == nil {
			// show all only when count is small in "send all" flow
			if len(recipients) > maxLines && shown >= maxLines {
				b.WriteString(i18n.T(lang, i18n.AdminBroadcastListTruncated, len(recipients)-maxLines))
				break
			}
		}
		if selected != nil && shown >= maxLines {
			extra := len(selected) - maxLines
			if extra < 0 {
				extra = 0
			}
			b.WriteString(i18n.T(lang, i18n.AdminBroadcastListTruncated, extra))
			break
		}
		vpn := strings.Join(rec.VPNUsernames, ", ")
		if vpn == "" {
			vpn = "—"
		}
		b.WriteString(i18n.T(lang, i18n.BroadcastRecipientLine, htmlEscape(rec.TelegramLabel), htmlEscape(vpn)))
		b.WriteString("\n")
		shown++
	}
	return strings.TrimSpace(b.String())
}

func truncateBroadcast(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	for len(s) > 0 && len(s) > maxBytes {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s + "…"
}
