package blockchain

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"cbw-airdrop/backend/config"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// ClaimSignature 后端签发的领取授权，用户携带此签名调用 vault.claim
type ClaimSignature struct {
	Amount    string `json:"amount"`
	AmountWei string `json:"amount_wei"`
	Nonce     string `json:"nonce"`
	Deadline  string `json:"deadline"`
	Signature string `json:"signature"` // 65 字节 hex: r||s||v，供前端直接传合约
	V         uint8  `json:"v"`
	R         string `json:"r"`
	S         string `json:"s"`
	VaultAddr string `json:"vault_address"`
	TokenAddr string `json:"token_address"`
	ChainID   int64  `json:"chain_id"`
}

// Signer 仅负责签发 claim 签名，不发送链上交易
type Signer struct {
	vault   common.Address
	token   common.Address
	chainID *big.Int
	key     []byte
}

// NewSigner 创建签名器
func NewSigner(cfg *config.Config) (*Signer, error) {
	if cfg.VaultAddress == "" || cfg.OperatorPrivateKey == "" || cfg.CBWTokenAddress == "" {
		return nil, fmt.Errorf("need VAULT_ADDRESS, CBW_TOKEN_ADDRESS, OPERATOR_PRIVATE_KEY")
	}
	key := strings.TrimPrefix(cfg.OperatorPrivateKey, "0x")
	keyBytes := common.FromHex(key)
	if len(keyBytes) != 32 {
		return nil, fmt.Errorf("invalid private key length")
	}
	if !common.IsHexAddress(cfg.VaultAddress) || !common.IsHexAddress(cfg.CBWTokenAddress) {
		return nil, fmt.Errorf("invalid vault or token address")
	}
	return &Signer{
		vault:   common.HexToAddress(cfg.VaultAddress),
		token:   common.HexToAddress(cfg.CBWTokenAddress),
		chainID: big.NewInt(cfg.ChainID),
		key:     keyBytes,
	}, nil
}

// SignClaim 签发领取授权，返回签名参数供前端调用 vault.claim
func (s *Signer) SignClaim(to string, amountWei *big.Int, deadline int64) (*ClaimSignature, error) {
	toAddr := common.HexToAddress(to)
	if toAddr == (common.Address{}) {
		return nil, fmt.Errorf("invalid to address")
	}
	nonceBytes := make([]byte, 32)
	if _, err := rand.Read(nonceBytes); err != nil {
		return nil, err
	}
	nonce := new(big.Int).SetBytes(nonceBytes)
	deadlineBig := big.NewInt(deadline)

	typedData := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"Claim": []apitypes.Type{
				{Name: "to", Type: "address"},
				{Name: "amount", Type: "uint256"},
				{Name: "nonce", Type: "uint256"},
				{Name: "deadline", Type: "uint256"},
			},
		},
		PrimaryType: "Claim",
		Domain: apitypes.TypedDataDomain{
			Name:              "AirdropVault",
			Version:           "1",
			ChainId:           math.NewHexOrDecimal256(s.chainID.Int64()),
			VerifyingContract: s.vault.Hex(),
		},
		Message: apitypes.TypedDataMessage{
			"to":       toAddr.Hex(),
			"amount":   amountWei.String(),
			"nonce":    nonce.String(),
			"deadline": deadlineBig.String(),
		},
	}
	digestBytes, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return nil, err
	}

	key, err := crypto.ToECDSA(s.key)
	if err != nil {
		return nil, err
	}
	sig, err := crypto.Sign(digestBytes, key)
	if err != nil {
		return nil, err
	}
	v := sig[64]
	if v < 27 {
		v += 27
	}
	sigBytes := make([]byte, 65)
	copy(sigBytes[:32], sig[:32])
	copy(sigBytes[32:64], sig[32:64])
	sigBytes[64] = v

	r := new(big.Int).SetBytes(sig[:32])
	sigS := new(big.Int).SetBytes(sig[32:64])

	amountHuman := new(big.Float).SetInt(amountWei)
	amountHuman.Quo(amountHuman, big.NewFloat(1e18))

	return &ClaimSignature{
		Amount:    amountHuman.Text('f', 0),
		AmountWei: amountWei.String(),
		Nonce:     nonce.String(),
		Deadline:  deadlineBig.String(),
		Signature: "0x" + common.Bytes2Hex(sigBytes),
		V:         v,
		R:         "0x" + common.Bytes2Hex(common.LeftPadBytes(r.Bytes(), 32)),
		S:         "0x" + common.Bytes2Hex(common.LeftPadBytes(sigS.Bytes(), 32)),
		VaultAddr: s.vault.Hex(),
		TokenAddr: s.token.Hex(),
		ChainID:   s.chainID.Int64(),
	}, nil
}
