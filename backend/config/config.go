package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port         string
	JWTSecret    string
	TokenName    string
	TokenSymbol  string
	// 链上配置：空投从 AirdropVault 发放
	RPCURL             string // 节点 RPC，如 https://sepolia.infura.io/v3/xxx
	VaultAddress       string // AirdropVault 合约地址
	CBWTokenAddress    string // CBW 代币合约地址
	OperatorPrivateKey string // operator 私钥（热钱包），用于调用 vault.withdraw
	ChainID            int64  // 链 ID，如 Sepolia=11155111
	// 数据库类型: sqlite | mysql
	DBType string
	// SQLite: 文件路径；MySQL: 不使用
	DatabasePath string
	// MySQL 连接参数（DBType=mysql 时使用）
	MySQLHost     string
	MySQLPort     string
	MySQLUser     string
	MySQLPassword string
	MySQLDatabase string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "cbw-airdrop-secret-change-in-production"
	}
	dbType := os.Getenv("DB_TYPE")
	if dbType == "" {
		dbType = "sqlite"
	}
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "./airdrop.db"
	}
	mysqlHost := os.Getenv("MYSQL_HOST")
	if mysqlHost == "" {
		mysqlHost = "127.0.0.1"
	}
	mysqlPort := os.Getenv("MYSQL_PORT")
	if mysqlPort == "" {
		mysqlPort = "3306"
	}
	mysqlUser := os.Getenv("MYSQL_USER")
	mysqlPassword := os.Getenv("MYSQL_PASSWORD")
	mysqlDatabase := os.Getenv("MYSQL_DATABASE")
	if mysqlDatabase == "" {
		mysqlDatabase = "cbw_airdrop"
	}
	rpcURL := os.Getenv("RPC_URL")
	vaultAddr := os.Getenv("VAULT_ADDRESS")
	cbwAddr := os.Getenv("CBW_TOKEN_ADDRESS")
	operatorKey := os.Getenv("OPERATOR_PRIVATE_KEY")
	chainID := int64(11155111) // 默认 Sepolia
	if cid := os.Getenv("CHAIN_ID"); cid != "" {
		if n, err := strconv.ParseInt(cid, 10, 64); err == nil {
			chainID = n
		}
	}
	return &Config{
		Port:               port,
		JWTSecret:          jwtSecret,
		TokenName:          "CBW",
		TokenSymbol:        "CBW",
		DBType:             dbType,
		DatabasePath:       dbPath,
		MySQLHost:          mysqlHost,
		MySQLPort:          mysqlPort,
		MySQLUser:          mysqlUser,
		MySQLPassword:      mysqlPassword,
		MySQLDatabase:      mysqlDatabase,
		RPCURL:             rpcURL,
		VaultAddress:       vaultAddr,
		CBWTokenAddress:    cbwAddr,
		OperatorPrivateKey: operatorKey,
		ChainID:            chainID,
	}
}

// ChainEnabled 是否已配置链上发放（用户直接调 vault.claim，后端只签名，需 Vault、CBW、Signer）
func (c *Config) ChainEnabled() bool {
	return c.VaultAddress != "" && c.CBWTokenAddress != "" && c.OperatorPrivateKey != ""
}

// DSN 返回当前数据库的 DSN（GORM 用）
func (c *Config) DSN() string {
	if c.DBType == "mysql" {
		// user:pass@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.MySQLUser, c.MySQLPassword, c.MySQLHost, c.MySQLPort, c.MySQLDatabase)
	}
	return c.DatabasePath
}
