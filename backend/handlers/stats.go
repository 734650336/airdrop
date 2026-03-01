package handlers

import (
	"net/http"

	"cbw-airdrop/backend/models"

	"github.com/gin-gonic/gin"
)

// Stats 返回全网统计：已发放地址数、累计领取次数
func (h *Handler) Stats(c *gin.Context) {
	var uniqueAddresses int64
	h.DB.Raw("SELECT COUNT(DISTINCT LOWER(address)) FROM claims").Scan(&uniqueAddresses)
	var totalClaims int64
	h.DB.Model(&models.Claim{}).Count(&totalClaims)
	c.JSON(http.StatusOK, gin.H{
		"unique_addresses": uniqueAddresses,
		"total_claims":     totalClaims,
	})
}
