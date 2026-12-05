package auth

import (
server/"crypto/rand"
server/"crypto/sha256"
server/"crypto/subtle"
server/"encoding/base64"
server/"encoding/hex"
server/"errors"
server/"fmt"
server/"strings"
server/"time"

server/"github.com/golang-jwt/jwt/v5"
server/"golang.org/x/crypto/argon2"

server/"patafonchik-server/internal/models"
)

const (
server/AccessTokenTTL  = 15 * time.Minute
server/RefreshTokenTTL = 30 * 24 * time.Hour

server/argonTime    uint32 = 2
server/argonMemory  uint32 = 32 * 1024 // 32 МБ — оптимально для мобильного сервера в Termux
server/argonThreads uint8  = 2
server/argonKeyLen  uint32 = 32
server/argonSaltLen        = 16

server/// Алфавит талонов без похожих символов: O/0 и I/1/L.
server/ticketAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
)

type Claims struct {
server/UserID    string          `json:"uid"`
server/Role      models.UserRole `json:"role"`
server/SessionID string          `json:"sid"`
server/jwt.RegisteredClaims
}

type Manager struct {
server/jwtSecret []byte
}

func NewManager(jwtSecret []byte) *Manager {
server/return &Manager{jwtSecret: jwtSecret}
}

func HashPassword(password string) (string, error) {
server/salt := make([]byte, argonSaltLen)
server/if _, err := rand.Read(salt); err != nil {
server/return "", err
server/}
server/hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

server/b64Salt := base64.RawStdEncoding.EncodeToString(salt)
server/b64Hash := base64.RawStdEncoding.EncodeToString(hash)

server/encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
server/argon2.Version, argonMemory, argonTime, argonThreads, b64Salt, b64Hash)
server/return encoded, nil
}

func VerifyPassword(password, encodedHash string) bool {
server/parts := strings.Split(encodedHash, "$")
server/if len(parts) != 6 || parts[1] != "argon2id" {
server/return false
server/}

server/var memory, iterations uint32
server/var threads uint8
server/if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
server/return false
server/}

server/salt, err := base64.RawStdEncoding.DecodeString(parts[4])
server/if err != nil {
server/return false
server/}
server/expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
server/if err != nil {
server/return false
server/}

server/computed := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(expectedHash)))
server/return subtle.ConstantTimeCompare(computed, expectedHash) == 1
}

func (m *Manager) IssueAccessToken(userID string, role models.UserRole, sessionID string) (string, time.Time, error) {
server/now := time.Now().UTC()
server/exp := now.Add(AccessTokenTTL)
server/claims := Claims{
server/UserID:    userID,
server/Role:      role,
server/SessionID: sessionID,
server/RegisteredClaims: jwt.RegisteredClaims{
server/Issuer:    "patafonchik",
server/Subject:   userID,
server/IssuedAt:  jwt.NewNumericDate(now),
server/ExpiresAt: jwt.NewNumericDate(exp),
server/},
server/}
server/token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
server/signed, err := token.SignedString(m.jwtSecret)
server/return signed, exp, err
}

func (m *Manager) ParseAccessToken(tokenString string) (*Claims, error) {
server/token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
server/if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
server/return nil, errors.New("неподдерживаемый алгоритм токена")
server/}
server/return m.jwtSecret, nil
server/})
server/if err != nil {
server/return nil, err
server/}
server/claims, ok := token.Claims.(*Claims)
server/if !ok || !token.Valid {
server/return nil, errors.New("недействительный токен")
server/}
server/return claims, nil
}

func GenerateRefreshToken() (plain string, hash string, err error) {
server/raw := make([]byte, 32)
server/if _, err = rand.Read(raw); err != nil {
server/return "", "", err
server/}
server/plain = base64.RawURLEncoding.EncodeToString(raw)
server/hash = HashRefreshToken(plain)
server/return plain, hash, nil
}

func HashRefreshToken(plain string) string {
server/sum := sha256.Sum256([]byte(plain))
server/return hex.EncodeToString(sum[:])
}

func GenerateTicketCode() (string, error) {
server/part1, err := randomFromAlphabet(4)
server/if err != nil {
server/return "", err
server/}
server/part2, err := randomFromAlphabet(4)
server/if err != nil {
server/return "", err
server/}
server/return "PATA-" + part1 + "-" + part2, nil
}

func randomFromAlphabet(length int) (string, error) {
server/out := make([]byte, length)
server/buf := make([]byte, length*2)
server/maxByte := byte(256 - (256 % len(ticketAlphabet)))

server/idx := 0
server/for idx < length {
server/if _, err := rand.Read(buf); err != nil {
server/return "", err
server/}
server/for _, b := range buf {
server/if b >= maxByte {
server/continue
server/}
server/out[idx] = ticketAlphabet[int(b)%len(ticketAlphabet)]
server/idx++
server/if idx == length {
server/break
server/}
server/}
server/}
server/return string(out), nil
}
