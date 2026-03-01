package handlers

import (
	"net/http"
	"strconv"
	"time"

	"cbw-airdrop/backend/models"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListCampaigns(c *gin.Context) {
	var list []models.Campaign
	if err := h.DB.Order("created_at DESC").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"campaigns": list})
}

func (h *Handler) GetCampaign(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var camp models.Campaign
	if err := h.DB.First(&camp, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "campaign not found"})
		return
	}
	c.JSON(http.StatusOK, camp)
}

func (h *Handler) CreateCampaign(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		TokenAmount string `json:"token_amount"`
		TotalSupply int64  `json:"total_supply"`
		StartAt     string `json:"start_at" binding:"required"`
		EndAt       string `json:"end_at" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.TokenAmount == "" {
		req.TokenAmount = "10"
	}
	if req.TotalSupply <= 0 {
		req.TotalSupply = 10000000
	}
	startAt, _ := time.Parse(time.RFC3339, req.StartAt)
	endAt, _ := time.Parse(time.RFC3339, req.EndAt)
	camp := models.Campaign{
		Name:        req.Name,
		Description: req.Description,
		TokenAmount: req.TokenAmount,
		TotalSupply: req.TotalSupply,
		StartAt:     startAt,
		EndAt:       endAt,
		Active:      true,
	}
	if err := h.DB.Create(&camp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": camp.ID, "message": "campaign created"})
}

func (h *Handler) UpdateCampaign(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		TokenAmount string `json:"token_amount"`
		TotalSupply *int64 `json:"total_supply"`
		StartAt     string `json:"start_at"`
		EndAt       string `json:"end_at"`
		Active      *bool  `json:"active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.TokenAmount != "" {
		updates["token_amount"] = req.TokenAmount
	}
	if req.TotalSupply != nil && *req.TotalSupply > 0 {
		updates["total_supply"] = *req.TotalSupply
	}
	if req.StartAt != "" {
		t, _ := time.Parse(time.RFC3339, req.StartAt)
		updates["start_at"] = t
	}
	if req.EndAt != "" {
		t, _ := time.Parse(time.RFC3339, req.EndAt)
		updates["end_at"] = t
	}
	if req.Active != nil {
		updates["active"] = *req.Active
	}
	if len(updates) > 0 {
		if err := h.DB.Model(&models.Campaign{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func (h *Handler) DeleteCampaign(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.DB.Delete(&models.Campaign{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
