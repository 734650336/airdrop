package models

import "time"

// Campaign 活动表（GORM 与 JSON 共用）
type Campaign struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	TokenAmount string    `gorm:"not null" json:"token_amount"`
	TotalSupply int64     `gorm:"not null;default:10000000" json:"total_supply"`
	StartAt     time.Time `gorm:"not null" json:"start_at"`
	EndAt       time.Time `gorm:"not null" json:"end_at"`
	Active      bool      `gorm:"default:true" json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Campaign) TableName() string { return "campaigns" }

// Whitelist 白名单（GORM 与 JSON 共用）
type Whitelist struct {
	ID         int64  `gorm:"primaryKey" json:"id"`
	CampaignID int64  `gorm:"uniqueIndex:idx_campaign_address;not null;index" json:"campaign_id"`
	Address    string `gorm:"uniqueIndex:idx_campaign_address;not null;index" json:"address"`
	Amount     string `gorm:"not null" json:"amount"`
}

func (Whitelist) TableName() string { return "whitelist" }

// Claim 领取记录（GORM 与 JSON 共用）
type Claim struct {
	ID         int64     `gorm:"primaryKey" json:"id"`
	CampaignID int64     `gorm:"not null;index" json:"campaign_id"`
	Address    string    `gorm:"not null" json:"address"`
	Amount     string    `gorm:"not null" json:"amount"`
	TxHash     string    `json:"tx_hash,omitempty"`
	ClaimedAt  time.Time `gorm:"autoCreateTime" json:"claimed_at"`
}

func (Claim) TableName() string { return "claims" }

// Admin 管理员（GORM 与 JSON 共用）
type Admin struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"size:64;unique;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

func (Admin) TableName() string { return "admins" }

type ClaimRequest struct {
	CampaignID int64  `json:"campaign_id"`
	Address    string `json:"address"`
	Signature  string `json:"signature"`
	Message    string `json:"message"`
}

type EligibilityResponse struct {
	Eligible bool   `json:"eligible"`
	Amount   string `json:"amount,omitempty"`
	Message  string `json:"message,omitempty"`
}
