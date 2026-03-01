package handlers

import (
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cbw-airdrop/backend/models"

	"github.com/gin-gonic/gin"
)

// CheckEligibility 不设白名单，每人每活动每天限领一次；数量为活动的 token_amount
func (h *Handler) CheckEligibility(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	address := strings.ToLower(strings.TrimSpace(c.Param("address")))
	if address == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "address required"})
		return
	}

	var camp models.Campaign
	if err := h.DB.Select("active", "token_amount", "total_supply", "start_at", "end_at").First(&camp, campaignID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "campaign not found"})
		return
	}
	if !camp.Active {
		c.JSON(http.StatusOK, models.EligibilityResponse{Eligible: false, Message: "活动未开启"})
		return
	}
	now := time.Now()
	if now.Before(camp.StartAt) {
		c.JSON(http.StatusOK, models.EligibilityResponse{Eligible: false, Message: "活动未开始"})
		return
	}
	if now.After(camp.EndAt) {
		c.JSON(http.StatusOK, models.EligibilityResponse{Eligible: false, Message: "活动已结束"})
		return
	}

	var totalClaimed int64
	if h.DB.Dialector.Name() == "sqlite" {
		h.DB.Model(&models.Claim{}).Where("campaign_id = ?", campaignID).Select("COALESCE(SUM(CAST(amount AS INTEGER)), 0)").Scan(&totalClaimed)
	} else {
		h.DB.Model(&models.Claim{}).Where("campaign_id = ?", campaignID).Select("COALESCE(SUM(CAST(amount AS SIGNED)), 0)").Scan(&totalClaimed)
	}
	if totalClaimed >= camp.TotalSupply {
		c.JSON(http.StatusOK, models.EligibilityResponse{Eligible: false, Message: "已领完"})
		return
	}

	today := time.Now().UTC().Format("2006-01-02")
	var claimedToday int64
	h.DB.Model(&models.Claim{}).Where("campaign_id = ? AND LOWER(address) = ? AND DATE(claimed_at) = ?", campaignID, address, today).Count(&claimedToday)
	if claimedToday > 0 {
		c.JSON(http.StatusOK, models.EligibilityResponse{Eligible: false, Message: "今日已领取，明天再来"})
		return
	}

	c.JSON(http.StatusOK, models.EligibilityResponse{Eligible: true, Amount: camp.TokenAmount})
}

// Claim 领取空投：不设白名单，每人每活动每天限领一次，数量为活动 token_amount
func (h *Handler) Claim(c *gin.Context) {
	var req models.ClaimRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if req.Address == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "address required"})
		return
	}

	var camp models.Campaign
	if err := h.DB.Select("active", "token_amount", "total_supply", "start_at", "end_at").First(&camp, req.CampaignID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "campaign not found"})
		return
	}
	if !camp.Active {
		c.JSON(http.StatusBadRequest, gin.H{"error": "活动未开启"})
		return
	}
	now := time.Now()
	if now.Before(camp.StartAt) || now.After(camp.EndAt) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不在活动时间内"})
		return
	}

	var totalClaimed int64
	if h.DB.Dialector.Name() == "sqlite" {
		h.DB.Model(&models.Claim{}).Where("campaign_id = ?", req.CampaignID).Select("COALESCE(SUM(CAST(amount AS INTEGER)), 0)").Scan(&totalClaimed)
	} else {
		h.DB.Model(&models.Claim{}).Where("campaign_id = ?", req.CampaignID).Select("COALESCE(SUM(CAST(amount AS SIGNED)), 0)").Scan(&totalClaimed)
	}
	if totalClaimed >= camp.TotalSupply {
		c.JSON(http.StatusBadRequest, gin.H{"error": "已领完"})
		return
	}

	today := time.Now().UTC().Format("2006-01-02")
	var claimedToday int64
	h.DB.Model(&models.Claim{}).Where("campaign_id = ? AND LOWER(address) = ? AND DATE(claimed_at) = ?", req.CampaignID, req.Address, today).Count(&claimedToday)
	if claimedToday > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "今日已领取，明天再来"})
		return
	}

	// 签发 claim 签名，用户自行调用 vault.claim
	if h.Signer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "链上未配置。请配置 VAULT_ADDRESS、CBW_TOKEN_ADDRESS、OPERATOR_PRIVATE_KEY"})
		return
	}
	amountWei := new(big.Int)
	if _, ok := amountWei.SetString(camp.TokenAmount, 10); !ok || amountWei.Sign() <= 0 {
		amountWei.SetInt64(10)
	}
	amountWei.Mul(amountWei, big.NewInt(1e18))
	deadline := time.Now().Unix() + 3600 // 1 小时有效
	sig, err := h.Signer.SignClaim(req.Address, amountWei, deadline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签发失败: " + err.Error()})
		return
	}

	if err := h.DB.Create(&models.Claim{
		CampaignID: req.CampaignID,
		Address:   req.Address,
		Amount:    camp.TokenAmount,
		TxHash:    "", // 用户提交链上交易后可通过 report-tx 回填
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "已签发，请确认钱包交易完成领取",
		"amount":      camp.TokenAmount,
		"address":     req.Address,
		"signature":   sig,
		"vault_addr":  sig.VaultAddr,
		"token_addr":  sig.TokenAddr,
		"chain_id":    sig.ChainID,
	})
}

// MyClaims 查询某地址的领取记录
func (h *Handler) MyClaims(c *gin.Context) {
	address := strings.ToLower(strings.TrimSpace(c.Param("address")))
	var claims []models.Claim
	h.DB.Where("LOWER(address) = ?", address).Order("claimed_at DESC").Find(&claims)
	if len(claims) == 0 {
		c.JSON(http.StatusOK, gin.H{"claims": []interface{}{}})
		return
	}
	campaignIDs := make([]int64, 0, len(claims))
	for _, c := range claims {
		campaignIDs = append(campaignIDs, c.CampaignID)
	}
	var campaigns []models.Campaign
	h.DB.Where("id IN ?", campaignIDs).Find(&campaigns)
	nameMap := make(map[int64]string)
	for _, cam := range campaigns {
		nameMap[cam.ID] = cam.Name
	}
	type row struct {
		ID         int64     `json:"id"`
		CampaignID int64     `json:"campaign_id"`
		Campaign   string    `json:"campaign_name"`
		Amount     string    `json:"amount"`
		TxHash     string    `json:"tx_hash"`
		ClaimedAt  time.Time `json:"claimed_at"`
	}
	list := make([]row, 0, len(claims))
	for _, cl := range claims {
		list = append(list, row{
			ID:         cl.ID,
			CampaignID: cl.CampaignID,
			Campaign:   nameMap[cl.CampaignID],
			Amount:     cl.Amount,
			TxHash:     cl.TxHash,
			ClaimedAt:  cl.ClaimedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"claims": list})
}

// ReportTx 用户完成链上 claim 后，上报 tx_hash 以更新领取记录
func (h *Handler) ReportTx(c *gin.Context) {
	var req struct {
		CampaignID int64  `json:"campaign_id"`
		Address    string `json:"address"`
		TxHash     string `json:"tx_hash"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	if req.Address == "" || req.TxHash == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "address and tx_hash required"})
		return
	}
	today := time.Now().UTC().Format("2006-01-02")
	var claim models.Claim
	err := h.DB.Where("campaign_id = ? AND LOWER(address) = ? AND DATE(claimed_at) = ? AND (tx_hash = '' OR tx_hash IS NULL)", req.CampaignID, req.Address, today).Order("claimed_at DESC").First(&claim).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到待更新的领取记录"})
		return
	}
	if err := h.DB.Model(&claim).Update("tx_hash", req.TxHash).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已更新", "tx_hash": req.TxHash})
}

// ListClaims 管理端：某活动的领取列表
func (h *Handler) ListClaims(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var list []models.Claim
	if err := h.DB.Where("campaign_id = ?", campaignID).Order("claimed_at DESC").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"claims": list})
}