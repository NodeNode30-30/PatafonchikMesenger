package config

import (
server/"crypto/rand"
server/"encoding/hex"
server/"errors"
server/"os"
server/"path/filepath"
server/"strings"
)

const (
server/AppVersion        = "1.0.0"
server/PublicChannelID   = "channel_public_patafonchik"
server/PublicChannelName = "Public Patafonchik"
server/MaxUploadBytes    = 50 * 1024 * 1024 // 50 МБ (с учётом лимитов Cloudflare)
)

type Config struct {
server/Port      string
server/DataDir   string
server/DBPath    string
server/UploadDir string
server/BackupDir string
server/SetupCode string
server/JWTSecret []byte
}

func Load() (*Config, error) {
server/port := strings.TrimSpace(os.Getenv("PORT"))
server/if port == "" {
server/port = "8080"
server/}

server/dataDir := strings.TrimSpace(os.Getenv("DATA_DIR"))
server/if dataDir == "" {
server/dataDir = "./data"
server/}

server/uploadDir := filepath.Join(dataDir, "uploads")
server/backupDir := filepath.Join(dataDir, "backups")
server/for _, dir := range []string{dataDir, uploadDir, backupDir} {
server/if err := os.MkdirAll(dir, 0o700); err != nil {
server/return nil, err
server/}
server/}

server/setupCode := strings.TrimSpace(os.Getenv("SETUP_CODE"))

server/jwtSecret, err := resolveJWTSecret(dataDir)
server/if err != nil {
server/return nil, err
server/}

server/return &Config{
server/Port:      port,
server/DataDir:   dataDir,
server/DBPath:    filepath.Join(dataDir, "patafonchik.db"),
server/UploadDir: uploadDir,
server/BackupDir: backupDir,
server/SetupCode: setupCode,
server/JWTSecret: jwtSecret,
server/}, nil
}

func resolveJWTSecret(dataDir string) ([]byte, error) {
server/envSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
server/if envSecret != "" {
server/if len(envSecret) < 32 {
server/return nil, errors.New("JWT_SECRET должен быть длиной не менее 32 символов")
server/}
server/return []byte(envSecret), nil
server/}

server/secretFile := filepath.Join(dataDir, ".jwt_secret")
server/if raw, err := os.ReadFile(secretFile); err == nil {
server/trimmed := strings.TrimSpace(string(raw))
server/if len(trimmed) >= 32 {
server/return []byte(trimmed), nil
server/}
server/}

server/buf := make([]byte, 32)
server/if _, err := rand.Read(buf); err != nil {
server/return nil, err
server/}
server/generated := hex.EncodeToString(buf)
server/if err := os.WriteFile(secretFile, []byte(generated), 0o600); err != nil {
server/return nil, err
server/}
server/return []byte(generated), nil
}
