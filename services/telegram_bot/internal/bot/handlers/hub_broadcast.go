package handlers

import (
	"context"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/bot/cbdata"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/i18n"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/repository"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/session"
)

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
	h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastAskMessage), backToAdminKeyboard(lang, ""))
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
	})
	h.showBroadcastPicker(ctx, chatID, lang, srcMsgID, recipients, nil)
}

func (h *Hub) showBroadcastPicker(ctx context.Context, chatID int64, lang string, srcMsgID int, recipients []repository.BroadcastRecipient, selected map[int64]bool) {
	if selected == nil {
		sess := h.deps.Sessions.Get(chatID)
		selected = make(map[int64]bool)
		for _, id := range sess.BufferBroadcastTargets {
			selected[id] = true
		}
	}
	const maxRows = 18
	rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(recipients)+2)
	for i, rec := range recipients {
		if i >= maxRows {
			break
		}
		prefix := "☐ "
		if selected[rec.ChatID] {
			prefix = "☑ "
		}
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				prefix+rec.Label,
				cbdata.AdminBroadcastToggle+strconv.FormatInt(rec.ChatID, 10),
			),
		))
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
	h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastSelectHint), &kb)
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
	h.showBroadcastPicker(ctx, chatID, lang, srcMsgID, recipients, nil)
}

func (h *Hub) FinishBroadcastSelection(ctx context.Context, chatID int64, lang string, srcMsgID int) {
	sess := h.deps.Sessions.Get(chatID)
	if len(sess.BufferBroadcastTargets) == 0 {
		h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastSelectEmpty), nil)
		return
	}
	sess.State = session.WaitingBroadcastMessage
	h.deps.Sessions.Set(chatID, sess)
	h.respond(chatID, srcMsgID, i18n.T(lang, i18n.AdminBroadcastAskMessage), backToAdminKeyboard(lang, ""))
}

func (h *Hub) HandleBroadcastMessage(ctx context.Context, chatID int64, text, lang string) {
	sess := h.deps.Sessions.Get(chatID)
	if len(sess.BufferBroadcastTargets) == 0 {
		h.deps.Sessions.Reset(chatID)
		h.SendAdminMenu(ctx, chatID, lang, 0)
		return
	}
	sess.BufferBroadcastText = text
	sess.State = session.WaitingBroadcastConfirm
	h.deps.Sessions.Set(chatID, sess)
	preview := i18n.T(lang, i18n.AdminBroadcastPreview,
		len(sess.BufferBroadcastTargets),
		htmlEscape(truncateBroadcast(text, 200)),
	)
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

func truncateBroadcast(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
