package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/mmtaee/ocserv-dashboard/api/pkg/request"
	"github.com/mmtaee/ocserv-dashboard/common/models"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/database"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/telegramcontacts"
	"gorm.io/gorm"
)

const telegramSettingsSingletonID uint = 1

type TelegramRepository struct {
	db *gorm.DB
}

type TelegramSettingsRepo interface {
	Settings(ctx context.Context) (*models.TelegramSettings, error)
	UpdateSettings(ctx context.Context, updates map[string]interface{}) (*models.TelegramSettings, error)
}

type TelegramAccountRepo interface {
	AccountsForOcservUser(ctx context.Context, ocservUserID uint) ([]models.TelegramAccount, error)
	DeleteAccount(ctx context.Context, id uint) error
	// PreferredLanguageForChat returns the language from the oldest linked telegram_accounts row for this chat, or empty if none.
	PreferredLanguageForChat(ctx context.Context, chatID int64) (string, error)
}

type TelegramPackageRepo interface {
	Packages(ctx context.Context, includeInactive bool) ([]models.TelegramPackage, error)
	PackageByID(ctx context.Context, id uint) (*models.TelegramPackage, error)
	CreatePackage(ctx context.Context, pkg *models.TelegramPackage) (*models.TelegramPackage, error)
	UpdatePackage(ctx context.Context, id uint, updates map[string]interface{}) (*models.TelegramPackage, error)
	DeletePackage(ctx context.Context, id uint) error
}

type TelegramRequestRepo interface {
	Requests(ctx context.Context, pagination *request.Pagination, status, requestType string, chatID int64) ([]models.TelegramRequest, int64, error)
	ListCustomers(ctx context.Context) ([]TelegramCustomer, error)
	RequestByID(ctx context.Context, id uint) (*models.TelegramRequest, error)
	UpdateRequestStatus(ctx context.Context, id uint, status string, adminNote *string) (*models.TelegramRequest, error)
	ApproveForPayment(ctx context.Context, id uint, adminNote *string) (*models.TelegramRequest, error)
	SetAwaitingPaymentMessageID(ctx context.Context, requestID uint, messageID int64) error
	ClearAwaitingPaymentMessageID(ctx context.Context, requestID uint) error
	SetPaymentMethod(ctx context.Context, requestID uint, method string) error
	DeleteRequest(ctx context.Context, id uint) error
	MarkDelivered(ctx context.Context, id uint, ocservUserID *uint) error
}

type TelegramRepositoryInterface interface {
	TelegramSettingsRepo
	TelegramAccountRepo
	TelegramPackageRepo
	TelegramRequestRepo
}

func NewTelegramRepository() *TelegramRepository {
	return &TelegramRepository{db: database.GetConnection()}
}

// TelegramCustomerVPNAccount is a VPN user linked to a Telegram chat.
type TelegramCustomerVPNAccount struct {
	OcservUserID uint   `json:"ocserv_user_id"`
	Username     string `json:"username"`
	UID          string `json:"uid"`
}

// TelegramCustomer groups linked VPN accounts and request stats per Telegram chat.
type TelegramCustomer struct {
	ChatID             int64                        `json:"chat_id"`
	TelegramUsername   string                       `json:"telegram_username"`
	VPNAccounts        []TelegramCustomerVPNAccount `json:"vpn_accounts"`
	RequestCount       int64                        `json:"request_count"`
	LastRequestAt      *time.Time                   `json:"last_request_at,omitempty"`
}

// ==========================
// Settings
// ==========================

func (r *TelegramRepository) Settings(ctx context.Context) (*models.TelegramSettings, error) {
	var s models.TelegramSettings
	err := r.db.WithContext(ctx).Where("id = ?", telegramSettingsSingletonID).First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s = models.TelegramSettings{
				ID:                  telegramSettingsSingletonID,
				DefaultLanguage:     models.TelegramLanguageEN,
				LowQuotaThresholdMB: 200,
			}
			if createErr := r.db.WithContext(ctx).Create(&s).Error; createErr != nil {
				return nil, createErr
			}
			return &s, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *TelegramRepository) UpdateSettings(ctx context.Context, updates map[string]interface{}) (*models.TelegramSettings, error) {
	if _, err := r.Settings(ctx); err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).
		Model(&models.TelegramSettings{}).
		Where("id = ?", telegramSettingsSingletonID).
		Updates(updates).Error; err != nil {
		return nil, err
	}

	return r.Settings(ctx)
}

// ==========================
// Accounts
// ==========================

func (r *TelegramRepository) AccountsForOcservUser(ctx context.Context, ocservUserID uint) ([]models.TelegramAccount, error) {
	var accounts []models.TelegramAccount
	err := r.db.WithContext(ctx).
		Where("ocserv_user_id = ?", ocservUserID).
		Order("created_at DESC").
		Find(&accounts).Error
	return accounts, err
}

func (r *TelegramRepository) DeleteAccount(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&models.TelegramAccount{}).Error
}

func (r *TelegramRepository) PreferredLanguageForChat(ctx context.Context, chatID int64) (string, error) {
	var acc models.TelegramAccount
	err := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		Order("id ASC").
		First(&acc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return acc.Language, nil
}

// ==========================
// Packages
// ==========================

func (r *TelegramRepository) Packages(ctx context.Context, includeInactive bool) ([]models.TelegramPackage, error) {
	var packages []models.TelegramPackage
	q := r.db.WithContext(ctx).Order("id ASC")
	if !includeInactive {
		q = q.Where("is_active = ?", true)
	}
	err := q.Find(&packages).Error
	return packages, err
}

func (r *TelegramRepository) PackageByID(ctx context.Context, id uint) (*models.TelegramPackage, error) {
	var pkg models.TelegramPackage
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *TelegramRepository) CreatePackage(ctx context.Context, pkg *models.TelegramPackage) (*models.TelegramPackage, error) {
	if err := r.db.WithContext(ctx).Create(pkg).Error; err != nil {
		return nil, err
	}
	return pkg, nil
}

func (r *TelegramRepository) UpdatePackage(ctx context.Context, id uint, updates map[string]interface{}) (*models.TelegramPackage, error) {
	if err := r.db.WithContext(ctx).
		Model(&models.TelegramPackage{}).
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.PackageByID(ctx, id)
}

func (r *TelegramRepository) DeletePackage(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&models.TelegramPackage{}).Error
}

// ==========================
// Requests
// ==========================

func (r *TelegramRepository) Requests(
	ctx context.Context,
	pagination *request.Pagination,
	status, requestType string,
	chatID int64,
) ([]models.TelegramRequest, int64, error) {
	applyFilters := func(q *gorm.DB) *gorm.DB {
		switch status {
		case models.TelegramRequestListFilterHistory:
			q = q.Where("status NOT IN ?", []string{
				models.TelegramRequestStatusPending,
				models.TelegramRequestStatusAwaitingPayment,
				models.TelegramRequestStatusPaymentUploaded,
			})
		case "":
		default:
			q = q.Where("status = ?", status)
		}
		if requestType != "" {
			q = q.Where("type = ?", requestType)
		}
		if chatID != 0 {
			q = q.Where("chat_id = ?", chatID)
		}
		return q
	}

	var total int64
	if err := applyFilters(r.db.WithContext(ctx).Model(&models.TelegramRequest{})).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	allowedOrder := map[string]struct{}{
		"created_at": {}, "id": {}, "status": {}, "type": {}, "updated_at": {},
	}
	if _, ok := allowedOrder[pagination.Order]; !ok {
		pagination.Order = "created_at"
	}

	var requests []models.TelegramRequest
	tx := request.Paginator(ctx, r.db, pagination)
	tx = applyFilters(tx)
	if err := tx.Find(&requests).Error; err != nil {
		return nil, 0, err
	}
	return requests, total, nil
}

func (r *TelegramRepository) allRequestsForContacts(ctx context.Context) ([]models.TelegramRequest, error) {
	var requests []models.TelegramRequest
	err := r.db.WithContext(ctx).
		Select("chat_id", "telegram_username", "target_ocserv_id", "desired_username", "type", "created_at").
		Order("created_at ASC").
		Find(&requests).Error
	return requests, err
}

func (r *TelegramRepository) ListCustomers(ctx context.Context) ([]TelegramCustomer, error) {
	var accounts []models.TelegramAccount
	if err := r.db.WithContext(ctx).Find(&accounts).Error; err != nil {
		return nil, err
	}
	requests, err := r.allRequestsForContacts(ctx)
	if err != nil {
		return nil, err
	}
	byChat := telegramcontacts.Aggregate(accounts, requests)
	if len(byChat) == 0 {
		return []TelegramCustomer{}, nil
	}

	ocservIDSet := make(map[uint]struct{})
	desiredNames := make([]string, 0)
	for _, c := range byChat {
		for _, id := range c.OcservUserIDs {
			ocservIDSet[id] = struct{}{}
		}
		desiredNames = append(desiredNames, c.DesiredVPNUsernames...)
	}
	ids := make([]uint, 0, len(ocservIDSet))
	for id := range ocservIDSet {
		ids = append(ids, id)
	}
	userByID := make(map[uint]models.OcservUser)
	if len(ids) > 0 {
		var users []models.OcservUser
		if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&users).Error; err != nil {
			return nil, err
		}
		for _, u := range users {
			userByID[u.ID] = u
		}
	}
	userByName := make(map[string]models.OcservUser)
	if len(desiredNames) > 0 {
		var byName []models.OcservUser
		if err := r.db.WithContext(ctx).Where("username IN ?", desiredNames).Find(&byName).Error; err != nil {
			return nil, err
		}
		for _, u := range byName {
			userByName[u.Username] = u
		}
	}

	out := make([]TelegramCustomer, 0, len(byChat))
	for _, chatID := range telegramcontacts.SortedChatIDs(byChat) {
		c := byChat[chatID]
		seenVPN := make(map[string]struct{})
		vpn := make([]TelegramCustomerVPNAccount, 0)
		for _, oid := range c.OcservUserIDs {
			u, ok := userByID[oid]
			if !ok || u.Username == "" {
				continue
			}
			if _, dup := seenVPN[u.Username]; dup {
				continue
			}
			seenVPN[u.Username] = struct{}{}
			vpn = append(vpn, TelegramCustomerVPNAccount{
				OcservUserID: u.ID,
				Username:     u.Username,
				UID:          u.UID,
			})
		}
		for _, name := range c.DesiredVPNUsernames {
			if _, dup := seenVPN[name]; dup {
				continue
			}
			if u, ok := userByName[name]; ok {
				seenVPN[name] = struct{}{}
				vpn = append(vpn, TelegramCustomerVPNAccount{
					OcservUserID: u.ID,
					Username:     u.Username,
					UID:          u.UID,
				})
			} else {
				seenVPN[name] = struct{}{}
				vpn = append(vpn, TelegramCustomerVPNAccount{
					Username: name,
				})
			}
		}
		sort.Slice(vpn, func(i, j int) bool { return vpn[i].Username < vpn[j].Username })

		var requestCount int64
		_ = r.db.WithContext(ctx).Model(&models.TelegramRequest{}).Where("chat_id = ?", chatID).Count(&requestCount).Error

		var lastReq models.TelegramRequest
		var lastAt *time.Time
		if err := r.db.WithContext(ctx).Where("chat_id = ?", chatID).Order("created_at DESC").First(&lastReq).Error; err == nil {
			t := lastReq.CreatedAt
			lastAt = &t
		}

		out = append(out, TelegramCustomer{
			ChatID:           chatID,
			TelegramUsername: c.TelegramUsername,
			VPNAccounts:      vpn,
			RequestCount:     requestCount,
			LastRequestAt:    lastAt,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastRequestAt == nil && out[j].LastRequestAt == nil {
			return out[i].ChatID < out[j].ChatID
		}
		if out[i].LastRequestAt == nil {
			return false
		}
		if out[j].LastRequestAt == nil {
			return true
		}
		return out[i].LastRequestAt.After(*out[j].LastRequestAt)
	})
	return out, nil
}

func (r *TelegramRepository) RequestByID(ctx context.Context, id uint) (*models.TelegramRequest, error) {
	var req models.TelegramRequest
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&req).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *TelegramRepository) UpdateRequestStatus(ctx context.Context, id uint, status string, adminNote *string) (*models.TelegramRequest, error) {
	updates := map[string]interface{}{"status": status}
	if adminNote != nil {
		updates["admin_note"] = *adminNote
	}
	if err := r.db.WithContext(ctx).
		Model(&models.TelegramRequest{}).
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.RequestByID(ctx, id)
}

// ApproveForPayment moves a pending request to awaiting_payment so the bot can send card details.
func (r *TelegramRepository) ApproveForPayment(ctx context.Context, id uint, adminNote *string) (*models.TelegramRequest, error) {
	updates := map[string]interface{}{
		"status":                      models.TelegramRequestStatusAwaitingPayment,
		"awaiting_payment_message_id": nil,
	}
	if adminNote != nil {
		updates["admin_note"] = *adminNote
	}
	if err := r.db.WithContext(ctx).
		Model(&models.TelegramRequest{}).
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.RequestByID(ctx, id)
}

func (r *TelegramRepository) SetAwaitingPaymentMessageID(ctx context.Context, requestID uint, messageID int64) error {
	return r.db.WithContext(ctx).
		Model(&models.TelegramRequest{}).
		Where("id = ?", requestID).
		Update("awaiting_payment_message_id", messageID).Error
}

func (r *TelegramRepository) ClearAwaitingPaymentMessageID(ctx context.Context, requestID uint) error {
	return r.db.WithContext(ctx).
		Model(&models.TelegramRequest{}).
		Where("id = ?", requestID).
		Updates(map[string]interface{}{"awaiting_payment_message_id": nil}).Error
}

func (r *TelegramRepository) SetPaymentMethod(ctx context.Context, requestID uint, method string) error {
	return r.db.WithContext(ctx).
		Model(&models.TelegramRequest{}).
		Where("id = ?", requestID).
		Update("payment_method", method).Error
}

// DeleteRequest removes a finished request row. Active pipeline statuses cannot be deleted.
func (r *TelegramRepository) DeleteRequest(ctx context.Context, id uint) error {
	var req models.TelegramRequest
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&req).Error; err != nil {
		return err
	}
	switch req.Status {
	case models.TelegramRequestStatusPending,
		models.TelegramRequestStatusAwaitingPayment,
		models.TelegramRequestStatusPaymentUploaded:
		return fmt.Errorf("cannot delete an active request (status=%s)", req.Status)
	}
	if req.ReceiptFilePath != "" {
		_ = os.Remove(req.ReceiptFilePath)
	}
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.TelegramRequest{}).Error
}

func (r *TelegramRepository) MarkDelivered(ctx context.Context, id uint, ocservUserID *uint) error {
	updates := map[string]interface{}{
		"status":       models.TelegramRequestStatusDelivered,
		"delivered_at": gorm.Expr("CURRENT_TIMESTAMP"),
	}
	if ocservUserID != nil {
		updates["target_ocserv_id"] = *ocservUserID
	}
	return r.db.WithContext(ctx).
		Model(&models.TelegramRequest{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// FormatTelegramAccountSummary returns a readable string summarizing how many
// links a chat has, useful for admin notifications.
func FormatTelegramAccountSummary(accounts []models.TelegramAccount) string {
	if len(accounts) == 0 {
		return "no linked accounts"
	}
	return fmt.Sprintf("%d linked account(s)", len(accounts))
}
