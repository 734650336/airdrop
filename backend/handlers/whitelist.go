package handlers

import (
	"net/http"
	"strconv"

	"cbw-airdrop/backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

func (h *Handler) GetWhitelist(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var list []models.Whitelist
	if err := h.DB.Where("campaign_id = ?", campaignID).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"whitelist": list})
}

func (h *Handler) AddWhitelist(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Address string `json:"address" binding:"required"`
		Amount  string `json:"amount" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	wl := models.Whitelist{CampaignID: campaignID, Address: req.Address, Amount: req.Amount}
	// SQLite: INSERT OR REPLACE 等价；MySQL: ON DUPLICATE KEY UPDATE（需唯一索引）
	if err := h.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "campaign_id"}, {Name: "address"}},
		DoUpdates: clause.AssignmentColumns([]string{"amount"}),
	}).Create(&wl).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "added"})
}

func (h *Handler) BulkAddWhitelist(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Entries []struct {
			Address string `json:"address" binding:"required"`
			Amount  string `json:"amount" binding:"required"`
		} `json:"entries" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for _, e := range req.Entries {
		wl := models.Whitelist{CampaignID: campaignID, Address: e.Address, Amount: e.Amount}
		h.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "campaign_id"}, {Name: "address"}},
			DoUpdates: clause.AssignmentColumns([]string{"amount"}),
		}).Create(&wl)
	}
	c.JSON(http.StatusOK, gin.H{"message": "bulk added", "count": len(req.Entries)})
}

func (h *Handler) RemoveWhitelist(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	address := c.Param("address")
	if err := h.DB.Where("campaign_id = ? AND address = ?", campaignID, address).Delete(&models.Whitelist{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "removed"})
}
