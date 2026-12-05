package models

import "time"

// 邀请链接状态
const (
	InviteStatusActive    = "active"    // 可用
	InviteStatusExpired   = "expired"   // 已过期
	InviteStatusExhausted = "exhausted" // 名额已满
	InviteStatusRevoked   = "revoked"   // 已撤销
	InviteStatusInvalid   = "invalid"   // token 不存在
)

// InviteLink 邀请链接：管理员创建，持链接者可自助注册普通用户。
// 有效期用绝对时间 ExpiresAt 表示，名额用 MaxUses/UsedCount 表示。
type InviteLink struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	Token     string     `json:"token" gorm:"uniqueIndex;size:64;not null"`
	CreatedBy uint       `json:"created_by" gorm:"index;not null"` // 创建者用户 ID
	MaxUses   int        `json:"max_uses" gorm:"not null;default:1"`
	UsedCount int        `json:"used_count" gorm:"not null;default:0"`
	ExpiresAt time.Time  `json:"expires_at" gorm:"index;not null"`
	RevokedAt *time.Time `json:"revoked_at"` // 非空表示已被管理员撤销
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Uses []InviteUse `json:"uses,omitempty" gorm:"foreignKey:InviteLinkID"`
}

// StatusAt 计算链接在给定时刻的状态
func (l InviteLink) StatusAt(now time.Time) string {
	if l.RevokedAt != nil {
		return InviteStatusRevoked
	}
	if !l.ExpiresAt.After(now) {
		return InviteStatusExpired
	}
	if l.UsedCount >= l.MaxUses {
		return InviteStatusExhausted
	}
	return InviteStatusActive
}

// Remaining 剩余可用名额（不小于 0）
func (l InviteLink) Remaining() int {
	if l.UsedCount >= l.MaxUses {
		return 0
	}
	return l.MaxUses - l.UsedCount
}

// InviteUse 一次通过邀请链接完成的注册记录，用于追溯“谁用这条链接注册的”
type InviteUse struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	InviteLinkID uint      `json:"invite_link_id" gorm:"index;not null"`
	UserID       uint      `json:"user_id" gorm:"index;not null"`
	Username     string    `json:"username" gorm:"size:20;not null"`
	IP           string    `json:"ip" gorm:"size:45"`
	CreatedAt    time.Time `json:"created_at"`
}
