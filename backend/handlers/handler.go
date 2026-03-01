package handlers

import (
	"cbw-airdrop/backend/blockchain"
	"cbw-airdrop/backend/config"

	"gorm.io/gorm"
)

type Handler struct {
	DB     *gorm.DB
	Cfg    *config.Config
	Signer *blockchain.Signer
}

func New(db *gorm.DB, cfg *config.Config) *Handler {
	h := &Handler{DB: db, Cfg: cfg}
	if cfg != nil && cfg.ChainEnabled() {
		if s, err := blockchain.NewSigner(cfg); err == nil {
			h.Signer = s
		}
	}
	return h
}
