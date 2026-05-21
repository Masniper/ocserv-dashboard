package handlers

import (
	"context"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mmtaee/ocserv-dashboard/telegram_bot/internal/i18n"
)

// channelMemberStatuses are Telegram chat member states that count as "joined".
var channelMemberStatuses = map[string]bool{
	"creator":       true,
	"administrator": true,
	"member":        true,
}

// IsChannelMember reports whether userID is a member of the configured required channel.
// When no channel is configured, returns true.
func (h *Hub) IsChannelMember(ctx context.Context, userID int64) bool {
	settings, err := h.deps.Repo.Settings(ctx)
	if err != nil || settings == nil || settings.RequiredChannelID == 0 {
		return true
	}
	cfg := tgbotapi.GetChatMemberConfig{
		ChatConfigWithUser: tgbotapi.ChatConfigWithUser{
			ChatID: settings.RequiredChannelID,
			UserID: userID,
		},
	}
	member, err := h.deps.API.GetChatMember(cfg)
	if err != nil {
		return false
	}
	if channelMemberStatuses[member.Status] {
		return true
	}
	// restricted users may still be members
	if member.Status == "restricted" && member.IsMember {
		return true
	}
	return false
}

// BlockIfNotChannelMember sends a join prompt when the user is not in the required channel.
// Returns true when the request was blocked. Admins are never blocked.
func (h *Hub) BlockIfNotChannelMember(ctx context.Context, chatID int64, srcMsgID int) bool {
	if h.IsAdmin(ctx, chatID) {
		return false
	}
	settings, err := h.deps.Repo.Settings(ctx)
	if err != nil || settings.RequiredChannelID == 0 {
		return false
	}
	if h.IsChannelMember(ctx, chatID) {
		return false
	}
	lang := h.LanguageFor(ctx, chatID)
	channelLabel := strings.TrimPrefix(strings.TrimSpace(settings.RequiredChannelUsername), "@")
	if channelLabel == "" {
		channelLabel = "channel"
	}
	text := i18n.T(lang, i18n.ChannelJoinRequired, htmlEscape(channelLabel))
	var kb *tgbotapi.InlineKeyboardMarkup
	if channelLabel != "channel" {
		url := "https://t.me/" + channelLabel
		markup := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonURL(i18n.T(lang, i18n.BtnJoinChannel), url),
			),
		)
		kb = &markup
	}
	h.respond(chatID, srcMsgID, text, kb)
	return true
}
