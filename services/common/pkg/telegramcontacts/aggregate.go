package telegramcontacts

import (
	"sort"
	"strings"

	"github.com/mmtaee/ocserv-dashboard/common/models"
)

// ChatContact is one Telegram private chat with optional linked VPN identities.
type ChatContact struct {
	ChatID             int64
	TelegramUsername   string
	Language           string
	OcservUserIDs      []uint
	DesiredVPNUsernames []string // from new-order requests when not linked yet
}

// Aggregate builds one entry per chat_id from linked accounts and bot requests.
// Request rows are applied in created_at order so the latest telegram_username wins.
func Aggregate(accounts []models.TelegramAccount, requests []models.TelegramRequest) map[int64]*ChatContact {
	byChat := make(map[int64]*ChatContact)

	get := func(chatID int64) *ChatContact {
		c, ok := byChat[chatID]
		if !ok {
			c = &ChatContact{ChatID: chatID}
			byChat[chatID] = c
		}
		return c
	}

	for _, a := range accounts {
		c := get(a.ChatID)
		if a.TelegramUsername != "" {
			c.TelegramUsername = normalizeUsername(a.TelegramUsername)
		}
		if a.Language != "" {
			c.Language = a.Language
		}
		c.OcservUserIDs = appendUniqueUint(c.OcservUserIDs, a.OcservUserID)
	}

	for _, r := range requests {
		c := get(r.ChatID)
		if r.TelegramUsername != "" {
			c.TelegramUsername = normalizeUsername(r.TelegramUsername)
		}
		if r.TargetOcservID != nil && *r.TargetOcservID > 0 {
			c.OcservUserIDs = appendUniqueUint(c.OcservUserIDs, *r.TargetOcservID)
		}
		if r.Type == models.TelegramRequestTypeNew && strings.TrimSpace(r.DesiredUsername) != "" {
			c.DesiredVPNUsernames = appendUniqueString(c.DesiredVPNUsernames, strings.TrimSpace(r.DesiredUsername))
		}
	}

	return byChat
}

// SortedChatIDs returns chat IDs sorted by numeric id for stable UI lists.
func SortedChatIDs(byChat map[int64]*ChatContact) []int64 {
	ids := make([]int64, 0, len(byChat))
	for id := range byChat {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func normalizeUsername(u string) string {
	return strings.TrimPrefix(strings.TrimSpace(u), "@")
}

func appendUniqueUint(list []uint, v uint) []uint {
	if v == 0 {
		return list
	}
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func appendUniqueString(list []string, v string) []string {
	if v == "" {
		return list
	}
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}
