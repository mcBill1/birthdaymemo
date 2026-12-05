package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mcbill1/birthdaymemo/internal/audit"
	"github.com/mcbill1/birthdaymemo/internal/auth"
	"github.com/mcbill1/birthdaymemo/internal/config"
	"github.com/mcbill1/birthdaymemo/internal/i18n"
	"github.com/mcbill1/birthdaymemo/internal/logger"
	"github.com/mcbill1/birthdaymemo/internal/models"
	"gorm.io/gorm"
)

const (
	// inviteMaxUsesLimit 单个链接允许的最大名额
	inviteMaxUsesLimit = 1000
	// inviteMaxDuration 单个链接允许的最长有效期
	inviteMaxDuration = 365 * 24 * time.Hour
	// inviteDefaultMaxUses 默认名额（管理员不填时按一次性处理）
	inviteDefaultMaxUses = 1
)

// 注册失败的内部原因，用于事务回滚后映射成具体提示
var (
	errInviteInvalid      = errors.New("invite invalid")
	errInviteExpired      = errors.New("invite expired")
	errInviteExhausted    = errors.New("invite exhausted")
	errInviteRevoked      = errors.New("invite revoked")
	errInviteUsernameUsed = errors.New("username taken")
)

// inviteUseDTO 已注册用户条目
type inviteUseDTO struct {
	Username  string    `json:"username"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

// inviteLinkDTO 邀请链接对外结构（含实时状态与剩余名额）
type inviteLinkDTO struct {
	ID        uint           `json:"id"`
	Token     string         `json:"token"`
	MaxUses   int            `json:"max_uses"`
	UsedCount int            `json:"used_count"`
	Remaining int            `json:"remaining"`
	Status    string         `json:"status"`
	ExpiresAt time.Time      `json:"expires_at"`
	RevokedAt *time.Time     `json:"revoked_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	Users     []inviteUseDTO `json:"users"`
}

func toInviteLinkDTO(l models.InviteLink, now time.Time) inviteLinkDTO {
	users := make([]inviteUseDTO, 0, len(l.Uses))
	for _, u := range l.Uses {
		users = append(users, inviteUseDTO{Username: u.Username, IP: u.IP, CreatedAt: u.CreatedAt})
	}
	return inviteLinkDTO{
		ID:        l.ID,
		Token:     l.Token,
		MaxUses:   l.MaxUses,
		UsedCount: l.UsedCount,
		Remaining: l.Remaining(),
		Status:    l.StatusAt(now),
		ExpiresAt: l.ExpiresAt,
		RevokedAt: l.RevokedAt,
		CreatedAt: l.CreatedAt,
		Users:     users,
	}
}

// newInviteToken 生成不可猜测的链接 token（32 字节随机数的十六进制）
func newInviteToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// ---- 管理员接口 ----

func (s *Server) listInviteLinks(w http.ResponseWriter, r *http.Request) {
	var links []models.InviteLink
	if err := s.db.Preload("Uses").Order("id desc").Find(&links).Error; err != nil {
		Fail(w, CodeInternal, i18n.T(s.cfg.Language, "error.internal"))
		return
	}
	now := time.Now()
	out := make([]inviteLinkDTO, 0, len(links))
	for _, l := range links {
		out = append(out, toInviteLinkDTO(l, now))
	}
	OK(w, out)
}

// createInviteLinkRequest 创建邀请链接请求
type createInviteLinkRequest struct {
	DurationValue int    `json:"duration_value"` // 有效期数值
	DurationUnit  string `json:"duration_unit"`  // minute | hour | day
	MaxUses       int    `json:"max_uses"`       // 名额，0 或缺省视为默认值
}

func (s *Server) createInviteLink(w http.ResponseWriter, r *http.Request) {
	var req createInviteLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Fail(w, CodeBadRequest, i18n.T(s.cfg.Language, "error.badRequest"))
		return
	}
	duration, err := inviteDuration(req.DurationValue, req.DurationUnit)
	if err != nil {
		Fail(w, CodeBadRequest, i18n.T(s.cfg.Language, "admin.inviteDurationInvalid"))
		return
	}
	maxUses := req.MaxUses
	if maxUses == 0 {
		maxUses = inviteDefaultMaxUses
	}
	if maxUses < 1 || maxUses > inviteMaxUsesLimit {
		Fail(w, CodeBadRequest, i18n.T(s.cfg.Language, "admin.inviteMaxUsesInvalid"))
		return
	}
	admin := userFromContext(r)
	if admin == nil {
		FailStatus(w, http.StatusUnauthorized, CodeUnauthorized, i18n.T(s.cfg.Language, "error.unauthorized"))
		return
	}
	token, err := newInviteToken()
	if err != nil {
		Fail(w, CodeInternal, i18n.T(s.cfg.Language, "error.internal"))
		return
	}
	link := models.InviteLink{
		Token:     token,
		CreatedBy: admin.ID,
		MaxUses:   maxUses,
		ExpiresAt: time.Now().Add(duration),
	}
	if err := s.db.Create(&link).Error; err != nil {
		Fail(w, CodeInternal, i18n.T(s.cfg.Language, "error.internal"))
		return
	}
	audit.Log(s.db, admin.ID, admin.Username, "create_invite_link", inviteAuditDetail(&link), ipFromContext(r))
	logger.Info("admin: invite link #%d created by '%s' max_uses=%d expires=%s ip=%s",
		link.ID, admin.Username, link.MaxUses, link.ExpiresAt.Format(time.RFC3339), ipFromContext(r))
	OK(w, toInviteLinkDTO(link, time.Now()))
}

// revokeInviteLink 撤销链接：只停止新注册，已注册账号不受影响
func (s *Server) revokeInviteLink(w http.ResponseWriter, r *http.Request) {
	admin := userFromContext(r)
	if admin == nil {
		FailStatus(w, http.StatusUnauthorized, CodeUnauthorized, i18n.T(s.cfg.Language, "error.unauthorized"))
		return
	}
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Fail(w, CodeBadRequest, i18n.T(s.cfg.Language, "error.badRequest"))
		return
	}
	var link models.InviteLink
	if err := s.db.First(&link, uint(id)).Error; err != nil {
		Fail(w, CodeNotFound, i18n.T(s.cfg.Language, "error.notFound"))
		return
	}
	if link.RevokedAt == nil {
		now := time.Now()
		if err := s.db.Model(&models.InviteLink{}).Where("id = ?", link.ID).Update("revoked_at", now).Error; err != nil {
			Fail(w, CodeInternal, i18n.T(s.cfg.Language, "error.internal"))
			return
		}
		link.RevokedAt = &now
		audit.Log(s.db, admin.ID, admin.Username, "revoke_invite_link", inviteAuditDetail(&link), ipFromContext(r))
		logger.Info("admin: invite link #%d revoked by '%s' ip=%s", link.ID, admin.Username, ipFromContext(r))
	}
	OK(w, toInviteLinkDTO(link, time.Now()))
}

// ---- 公开接口 ----

// inviteInfo 邀请链接状态响应
type inviteInfo struct {
	Status    string    `json:"status"`
	Remaining int       `json:"remaining"`
	MaxUses   int       `json:"max_uses"`
	ExpiresAt time.Time `json:"expires_at"`
	/* 保留零值字段，前端按 status 分支渲染 */
}

func (s *Server) getInviteInfo(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	var link models.InviteLink
	if err := s.db.Where("token = ?", token).First(&link).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			OK(w, inviteInfo{Status: models.InviteStatusInvalid})
			return
		}
		Fail(w, CodeInternal, i18n.T(s.cfg.Language, "error.internal"))
		return
	}
	OK(w, inviteInfo{
		Status:    link.StatusAt(time.Now()),
		Remaining: link.Remaining(),
		MaxUses:   link.MaxUses,
		ExpiresAt: link.ExpiresAt,
	})
}

// registerRequest 通过邀请链接注册的请求
type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) registerViaInvite(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Fail(w, CodeBadRequest, i18n.T(s.cfg.Language, "error.badRequest"))
		return
	}
	lang := s.cfg.Language
	username := strings.TrimSpace(req.Username)
	if err := config.ValidateUsername(username, lang); err != nil {
		Fail(w, CodeBadRequest, err.Error())
		return
	}
	if err := config.ValidatePassword(req.Password, lang); err != nil {
		Fail(w, CodeBadRequest, err.Error())
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		Fail(w, CodeInternal, i18n.T(lang, "error.internal"))
		return
	}
	token := chi.URLParam(r, "token")
	ip := ipFromContext(r)
	var created models.User
	// 名额抢占放在事务里：条件更新保证并发注册不会超出 MaxUses
	err = s.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		var link models.InviteLink
		if err := tx.Where("token = ?", token).First(&link).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errInviteInvalid
			}
			return err
		}
		switch link.StatusAt(now) {
		case models.InviteStatusRevoked:
			return errInviteRevoked
		case models.InviteStatusExpired:
			return errInviteExpired
		case models.InviteStatusExhausted:
			return errInviteExhausted
		}
		var existing int64
		if err := tx.Model(&models.User{}).Where("username = ?", username).Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return errInviteUsernameUsed
		}
		claim := tx.Model(&models.InviteLink{}).
			Where("id = ? AND used_count < max_uses AND revoked_at IS NULL AND expires_at > ?", link.ID, now).
			Updates(map[string]any{"used_count": gorm.Expr("used_count + 1"), "updated_at": now})
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected == 0 {
			return errInviteExhausted
		}
		created = models.User{
			Username:        username,
			PasswordHash:    hash,
			Role:            models.RoleUser,
			Language:        s.cfg.Language,
			Theme:           models.ThemeLight,
			ThemeColor:      models.ThemeColorBlue,
			TopbarRangeDays: 30,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		use := models.InviteUse{
			InviteLinkID: link.ID,
			UserID:       created.ID,
			Username:     created.Username,
			IP:           ip,
		}
		return tx.Create(&use).Error
	})
	switch {
	case err == nil:
	case errors.Is(err, errInviteInvalid):
		Fail(w, CodeNotFound, i18n.T(lang, "register.invalid"))
		return
	case errors.Is(err, errInviteExpired):
		Fail(w, CodeForbidden, i18n.T(lang, "register.expired"))
		return
	case errors.Is(err, errInviteExhausted):
		Fail(w, CodeForbidden, i18n.T(lang, "register.exhausted"))
		return
	case errors.Is(err, errInviteRevoked):
		Fail(w, CodeForbidden, i18n.T(lang, "register.revoked"))
		return
	case errors.Is(err, errInviteUsernameUsed):
		Fail(w, CodeBadRequest, i18n.T(lang, "error.usernameExists"))
		return
	default:
		logger.Error("invite register failed: %v", err)
		Fail(w, CodeInternal, i18n.T(lang, "error.internal"))
		return
	}
	audit.Log(s.db, created.ID, created.Username, "register_via_invite", "registered through invite link", ip)
	logger.Info("invite register: user='%s' ip=%s", created.Username, ip)
	OK(w, map[string]any{"username": created.Username})
}

// inviteDuration 把“数值 + 单位”换算成时长
func inviteDuration(value int, unit string) (time.Duration, error) {
	if value < 1 {
		return 0, errors.New("invalid duration value")
	}
	var d time.Duration
	switch strings.ToLower(unit) {
	case "minute":
		d = time.Duration(value) * time.Minute
	case "hour":
		d = time.Duration(value) * time.Hour
	case "day":
		d = time.Duration(value) * 24 * time.Hour
	default:
		return 0, errors.New("invalid duration unit")
	}
	if d > inviteMaxDuration {
		return 0, errors.New("duration too long")
	}
	return d, nil
}

// inviteAuditDetail 审计日志里记录的链接摘要（不含 token，避免日志泄露可注册凭据）
func inviteAuditDetail(link *models.InviteLink) string {
	return "invite #" + strconv.Itoa(int(link.ID)) + " max_uses=" + strconv.Itoa(link.MaxUses)
}
