package handlers

import (
server/"context" // ⚠️ добавлено: используется в createSessionTx
server/"crypto/subtle"
server/"database/sql"
server/"errors"
server/"fmt"
server/"net/http"
server/"strings"
server/"time"

server/"github.com/google/uuid"

server/"patafonchik-server/internal/auth"
server/"patafonchik-server/internal/config"
server/"patafonchik-server/internal/db"
server/"patafonchik-server/internal/middleware"
server/"patafonchik-server/internal/models"
server/"patafonchik-server/internal/ws"
)

type AuthHandler struct {
server/Cfg         *config.Config
server/Store       *db.Store
server/AuthManager *auth.Manager
server/Hub         *ws.Hub
server/Limiter     *auth.RateLimiter
}

func NewAuthHandler(cfg *config.Config, store *db.Store, mgr *auth.Manager, hub *ws.Hub) *AuthHandler {
server/return &AuthHandler{
server/Cfg:         cfg,
server/Store:       store,
server/AuthManager: mgr,
server/Hub:         hub,
server/Limiter:     auth.NewRateLimiter(5, 60*time.Second),
server/}
}

func (h *AuthHandler) Status(w http.ResponseWriter, r *http.Request) {
server/hasAdmin, err := h.Store.HasAdmin(r.Context())
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка проверки состояния сервера")
server/return
server/}
server/WriteJSON(w, http.StatusOK, map[string]any{
server/"needs_setup": !hasAdmin,
server/"version":     config.AppVersion,
server/})
}

type setupRequest struct {
server/SetupCode   string `json:"setup_code"`
server/Username    string `json:"username"`
server/Password    string `json:"password"`
server/DisplayName string `json:"display_name"`
server/DeviceName  string `json:"device_name"`
}

func (h *AuthHandler) Setup(w http.ResponseWriter, r *http.Request) {
server/ip := middleware.ClientIP(r)
server/limitKey := "setup:" + ip
server/if allowed, retrySec := h.Limiter.Check(limitKey); !allowed {
server/WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Слишком много попыток. Подождите %d сек.", retrySec))
server/return
server/}

server/hasAdmin, err := h.Store.HasAdmin(r.Context())
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка базы данных")
server/return
server/}
server/if hasAdmin {
server/WriteError(w, http.StatusForbidden, "Первичная настройка уже выполнена и закрыта навсегда")
server/return
server/}
server/if h.Cfg.SetupCode == "" {
server/WriteError(w, http.StatusForbidden, "На сервере не задана переменная SETUP_CODE")
server/return
server/}

server/var req setupRequest
server/if err := DecodeJSON(r, &req); err != nil {
server/WriteError(w, http.StatusBadRequest, "Некорректный формат запроса")
server/return
server/}

server/codeMatch := len(req.SetupCode) == len(h.Cfg.SetupCode) &&
server/subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.SetupCode)), []byte(h.Cfg.SetupCode)) == 1
server/if !codeMatch {
server/delay := h.Limiter.RecordFailure(limitKey)
server/time.Sleep(delay)
server/WriteError(w, http.StatusForbidden, "Неверный код установки")
server/return
server/}

server/username, errMsg := ValidateUsername(req.Username)
server/if errMsg != "" {
server/WriteError(w, http.StatusBadRequest, errMsg)
server/return
server/}
server/displayName, errMsg := ValidateDisplayName(req.DisplayName)
server/if errMsg != "" {
server/WriteError(w, http.StatusBadRequest, errMsg)
server/return
server/}
server/if errMsg := ValidatePassword(req.Password); errMsg != "" {
server/WriteError(w, http.StatusBadRequest, errMsg)
server/return
server/}

server/pwHash, err := auth.HashPassword(req.Password)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка обработки пароля")
server/return
server/}

server/now := time.Now().UTC()
server/adminID := uuid.NewString()

server/tx, err := h.Store.SQL.BeginTx(r.Context(), nil)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка базы данных")
server/return
server/}
server/defer tx.Rollback()

server/var adminCount int
server/if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&adminCount); err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка базы данных")
server/return
server/}
server/if adminCount > 0 {
server/WriteError(w, http.StatusForbidden, "Первичная настройка уже завершена")
server/return
server/}

server/_, err = tx.ExecContext(r.Context(), `
server/INSERT INTO users (
server/id, username, display_name, password_hash, role, bio,
server/privacy_last_seen, privacy_avatar, privacy_read_receipts,
server/last_seen_at, created_at, updated_at
server/) VALUES (?, ?, ?, ?, 'admin', '', 'everyone', 'everyone', 1, ?, ?, ?)
server/`, adminID, username, displayName, pwHash, now, now, now)
server/if err != nil {
server/WriteError(w, http.StatusConflict, "Этот логин уже занят")
server/return
server/}

server/if err := CreateSystemChannelTx(r.Context(), tx, adminID, now); err != nil {
server/WriteError(w, http.StatusInternalServerError, "Не удалось создать канал Public Patafonchik")
server/return
server/}

server/tokens, err := h.createSessionTx(r.Context(), tx, adminID, models.RoleAdmin, req.DeviceName, ip, r.UserAgent(), now)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Не удалось создать сессию")
server/return
server/}

server/if err := tx.Commit(); err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка сохранения данных")
server/return
server/}

server/h.Limiter.Reset(limitKey)
server/user, _ := h.Store.GetUserByID(r.Context(), adminID)
server/WriteJSON(w, http.StatusCreated, map[string]any{
server/"user":   user,
server/"tokens": tokens,
server/})
}

type ticketCheckRequest struct {
server/Code string `json:"code"`
}

func (h *AuthHandler) CheckTicket(w http.ResponseWriter, r *http.Request) {
server/ip := middleware.ClientIP(r)
server/limitKey := "ticket_ip:" + ip
server/if allowed, retrySec := h.Limiter.Check(limitKey); !allowed {
server/WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Слишком много проверок талона. Подождите %d сек.", retrySec))
server/return
server/}

server/var req ticketCheckRequest
server/if err := DecodeJSON(r, &req); err != nil {
server/WriteError(w, http.StatusBadRequest, "Некорректный запрос")
server/return
server/}

server/code, validFormat := NormalizeTicketCode(req.Code)
server/if !validFormat {
server/delay := h.Limiter.RecordFailure(limitKey)
server/time.Sleep(delay)
server/WriteError(w, http.StatusBadRequest, "Талон должен иметь формат PATA-XXXX-XXXX")
server/return
server/}

server/ticket, err := getTicketByCode(r.Context(), h.Store.SQL, code)
server/if err != nil {
server/delay := h.Limiter.RecordFailure(limitKey)
server/time.Sleep(delay)
server/WriteError(w, http.StatusNotFound, "Талон не найден")
server/return
server/}

server/status := ticket.ComputeStatus(time.Now().UTC())
server/if status != models.TicketActive {
server/delay := h.Limiter.RecordFailure(limitKey)
server/time.Sleep(delay)
server/WriteError(w, http.StatusForbidden, ticketStatusErrorMessage(status))
server/return
server/}

server/WriteJSON(w, http.StatusOK, map[string]any{
server/"valid":      true,
server/"code":       ticket.Code,
server/"expires_at": ticket.ExpiresAt,
server/})
}

type registerRequest struct {
server/TicketCode  string `json:"ticket_code"`
server/Username    string `json:"username"`
server/Password    string `json:"password"`
server/DisplayName string `json:"display_name"`
server/DeviceName  string `json:"device_name"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
server/ip := middleware.ClientIP(r)
server/limitKey := "register_ip:" + ip
server/if allowed, retrySec := h.Limiter.Check(limitKey); !allowed {
server/WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Слишком много попыток регистрации. Подождите %d сек.", retrySec))
server/return
server/}

server/var req registerRequest
server/if err := DecodeJSON(r, &req); err != nil {
server/WriteError(w, http.StatusBadRequest, "Некорректный формат запроса")
server/return
server/}

server/code, validFormat := NormalizeTicketCode(req.TicketCode)
server/if !validFormat {
server/delay := h.Limiter.RecordFailure(limitKey)
server/time.Sleep(delay)
server/WriteError(w, http.StatusBadRequest, "Неверный формат талона")
server/return
server/}

server/username, errMsg := ValidateUsername(req.Username)
server/if errMsg != "" {
server/WriteError(w, http.StatusBadRequest, errMsg)
server/return
server/}
server/displayName, errMsg := ValidateDisplayName(req.DisplayName)
server/if errMsg != "" {
server/WriteError(w, http.StatusBadRequest, errMsg)
server/return
server/}
server/if errMsg := ValidatePassword(req.Password); errMsg != "" {
server/WriteError(w, http.StatusBadRequest, errMsg)
server/return
server/}

server/pwHash, err := auth.HashPassword(req.Password)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка обработки пароля")
server/return
server/}

server/now := time.Now().UTC()
server/tx, err := h.Store.SQL.BeginTx(r.Context(), nil)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка базы данных")
server/return
server/}
server/defer tx.Rollback()

server/ticket, err := getTicketByCodeTx(r.Context(), tx, code)
server/if err != nil {
server/delay := h.Limiter.RecordFailure(limitKey)
server/time.Sleep(delay)
server/WriteError(w, http.StatusNotFound, "Талон не найден")
server/return
server/}
server/if status := ticket.ComputeStatus(now); status != models.TicketActive {
server/delay := h.Limiter.RecordFailure(limitKey)
server/time.Sleep(delay)
server/WriteError(w, http.StatusForbidden, ticketStatusErrorMessage(status))
server/return
server/}

server/res, err := tx.ExecContext(r.Context(), `
server/UPDATE tickets
server/SET used_count = used_count + 1
server/WHERE id = ?
server/  AND revoked_at IS NULL
server/  AND used_count < max_uses
server/  AND (expires_at IS NULL OR expires_at > ?)
server/`, ticket.ID, now)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка проверки талона")
server/return
server/}
server/rows, _ := res.RowsAffected()
server/if rows != 1 {
server/WriteError(w, http.StatusForbidden, "Талон уже использован или истёк")
server/return
server/}

server/userID := uuid.NewString()
server/_, err = tx.ExecContext(r.Context(), `
server/INSERT INTO users (
server/id, username, display_name, password_hash, role, bio,
server/registered_ticket_id, privacy_last_seen, privacy_avatar,
server/privacy_read_receipts, last_seen_at, created_at, updated_at
server/) VALUES (?, ?, ?, ?, 'user', '', ?, 'everyone', 'everyone', 1, ?, ?, ?)
server/`, userID, username, displayName, pwHash, ticket.ID, now, now, now)
server/if err != nil {
server/WriteError(w, http.StatusConflict, "Этот логин уже занят")
server/return
server/}

server/if err := SubscribeToSystemChannelTx(r.Context(), tx, userID, now); err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка подписки на канал")
server/return
server/}

server/tokens, err := h.createSessionTx(r.Context(), tx, userID, models.RoleUser, req.DeviceName, ip, r.UserAgent(), now)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Не удалось создать сессию")
server/return
server/}

server/if err := tx.Commit(); err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка сохранения регистрации")
server/return
server/}

server/h.Limiter.Reset(limitKey)
server/user, _ := h.Store.GetUserByID(r.Context(), userID)
server/WriteJSON(w, http.StatusCreated, map[string]any{
server/"user":   user,
server/"tokens": tokens,
server/})
}

type loginRequest struct {
server/Username   string `json:"username"`
server/Password   string `json:"password"`
server/DeviceName string `json:"device_name"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
server/ip := middleware.ClientIP(r)
server/var req loginRequest
server/if err := DecodeJSON(r, &req); err != nil {
server/WriteError(w, http.StatusBadRequest, "Некорректный формат запроса")
server/return
server/}

server/cleanUsername := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(req.Username, "@")))
server/ipKey := "login_ip:" + ip
server/userKey := "login_user:" + cleanUsername

server/if allowed, retrySec := h.Limiter.Check(ipKey); !allowed {
server/WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Слишком много неудачных попыток входа. Подождите %d сек.", retrySec))
server/return
server/}
server/if cleanUsername != "" {
server/if allowed, retrySec := h.Limiter.Check(userKey); !allowed {
server/WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("Слишком много попыток для этого логина. Подождите %d сек.", retrySec))
server/return
server/}
server/}

server/user, err := h.Store.GetUserByUsername(r.Context(), cleanUsername)
server/if err != nil || !auth.VerifyPassword(req.Password, user.PasswordHash) {
server/d1 := h.Limiter.RecordFailure(ipKey)
server/d2 := h.Limiter.RecordFailure(userKey)
server/if d2 > d1 {
server/d1 = d2
server/}
server/time.Sleep(d1)
server/WriteError(w, http.StatusUnauthorized, "Неверный логин или пароль")
server/return
server/}

server/if user.IsBanned {
server/WriteError(w, http.StatusForbidden, "Ваш аккаунт заблокирован администратором")
server/return
server/}

server/now := time.Now().UTC()
server/tx, err := h.Store.SQL.BeginTx(r.Context(), nil)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка базы данных")
server/return
server/}
server/defer tx.Rollback()

server/_, _ = tx.ExecContext(r.Context(), `UPDATE users SET last_seen_at = ? WHERE id = ?`, now, user.ID)
server/tokens, err := h.createSessionTx(r.Context(), tx, user.ID, user.Role, req.DeviceName, ip, r.UserAgent(), now)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка создания сессии")
server/return
server/}
server/if err := tx.Commit(); err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка сохранения сессии")
server/return
server/}

server/h.Limiter.Reset(ipKey)
server/h.Limiter.Reset(userKey)
server/user.IsOnline = h.Hub.IsOnline(user.ID)

server/WriteJSON(w, http.StatusOK, map[string]any{
server/"user":   user,
server/"tokens": tokens,
server/})
}

type refreshRequest struct {
server/RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
server/var req refreshRequest
server/if err := DecodeJSON(r, &req); err != nil || strings.TrimSpace(req.RefreshToken) == "" {
server/WriteError(w, http.StatusBadRequest, "Не указан refresh-токен")
server/return
server/}

server/hash := auth.HashRefreshToken(strings.TrimSpace(req.RefreshToken))
server/sess, err := h.Store.GetSessionByRefreshHash(r.Context(), hash)
server/if err != nil {
server/if errors.Is(err, sql.ErrNoRows) {
server/WriteError(w, http.StatusUnauthorized, "Сессия не найдена")
server/return
server/}
server/WriteError(w, http.StatusInternalServerError, "Ошибка проверки сессии")
server/return
server/}

server/now := time.Now().UTC()
server/if sess.RevokedAt != nil || now.After(sess.ExpiresAt) {
server/WriteError(w, http.StatusUnauthorized, "Сессия истекла, войдите заново")
server/return
server/}

server/user, err := h.Store.GetUserByID(r.Context(), sess.UserID)
server/if err != nil {
server/WriteError(w, http.StatusUnauthorized, "Пользователь не найден")
server/return
server/}
server/if user.IsBanned {
server/WriteError(w, http.StatusForbidden, "Аккаунт заблокирован")
server/return
server/}

server/newPlain, newHash, err := auth.GenerateRefreshToken()
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка обновления сессии")
server/return
server/}
server/newRefreshExp := now.Add(auth.RefreshTokenTTL)
server/_, err = h.Store.SQL.ExecContext(r.Context(), `
server/UPDATE sessions
server/SET refresh_token_hash = ?, expires_at = ?
server/WHERE id = ? AND revoked_at IS NULL
server/`, newHash, newRefreshExp, sess.ID)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка обновления токена")
server/return
server/}

server/accessToken, accessExp, err := h.AuthManager.IssueAccessToken(user.ID, user.Role, sess.ID)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка генерации токена")
server/return
server/}

server/WriteJSON(w, http.StatusOK, map[string]any{
server/"user": user,
server/"tokens": models.AuthTokens{
server/AccessToken:  accessToken,
server/RefreshToken: newPlain,
server/ExpiresAt:    accessExp,
server/},
server/})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
server/user, ok := middleware.UserFromContext(r.Context())
server/sessionID := middleware.SessionIDFromContext(r.Context())
server/if !ok || sessionID == "" {
server/WriteError(w, http.StatusUnauthorized, "Требуется авторизация")
server/return
server/}

server/now := time.Now().UTC()
server/_, err := h.Store.SQL.ExecContext(r.Context(), `
server/UPDATE sessions SET revoked_at = ? WHERE id = ? AND user_id = ?
server/`, now, sessionID, user.ID)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка завершения сессии")
server/return
server/}

server/h.Hub.KickSession(user.ID, sessionID)
server/WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type changePasswordRequest struct {
server/OldPassword string `json:"old_password"`
server/NewPassword string `json:"new_password"`
}

func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
server/user, ok := middleware.UserFromContext(r.Context())
server/if !ok {
server/WriteError(w, http.StatusUnauthorized, "Требуется авторизация")
server/return
server/}
server/currentSession := middleware.SessionIDFromContext(r.Context())

server/var req changePasswordRequest
server/if err := DecodeJSON(r, &req); err != nil {
server/WriteError(w, http.StatusBadRequest, "Некорректный формат запроса")
server/return
server/}
server/if !auth.VerifyPassword(req.OldPassword, user.PasswordHash) {
server/WriteError(w, http.StatusForbidden, "Текущий пароль указан неверно")
server/return
server/}
server/if errMsg := ValidatePassword(req.NewPassword); errMsg != "" {
server/WriteError(w, http.StatusBadRequest, errMsg)
server/return
server/}

server/newHash, err := auth.HashPassword(req.NewPassword)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка хеширования пароля")
server/return
server/}

server/now := time.Now().UTC()
server/_, err = h.Store.SQL.ExecContext(r.Context(), `
server/UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?
server/`, newHash, now, user.ID)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка сохранения пароля")
server/return
server/}

server/// Завершаем все остальные сессии, оставляя текущую.
server/_, _ = h.Store.SQL.ExecContext(r.Context(), `
server/UPDATE sessions SET revoked_at = ? WHERE user_id = ? AND id != ? AND revoked_at IS NULL
server/`, now, user.ID, currentSession)

server/WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *AuthHandler) createSessionTx(ctx context.Context, tx *sql.Tx, userID string, role models.UserRole, deviceName, ip, ua string, now time.Time) (*models.AuthTokens, error) {
server/sessionID := uuid.NewString()
server/plainRefresh, refreshHash, err := auth.GenerateRefreshToken()
server/if err != nil {
server/return nil, err
server/}

server/if len(deviceName) > 80 {
server/deviceName = deviceName[:80]
server/}
server/if len(ua) > 200 {
server/ua = ua[:200]
server/}

server/_, err = tx.ExecContext(ctx, `
server/INSERT INTO sessions (id, user_id, refresh_token_hash, device_name, ip_address, user_agent, expires_at, created_at)
server/VALUES (?, ?, ?, ?, ?, ?, ?, ?)
server/`, sessionID, userID, refreshHash, strings.TrimSpace(deviceName), ip, ua, now.Add(auth.RefreshTokenTTL), now)
server/if err != nil {
server/return nil, err
server/}

server/accessToken, accessExp, err := h.AuthManager.IssueAccessToken(userID, role, sessionID)
server/if err != nil {
server/return nil, err
server/}

server/return &models.AuthTokens{
server/AccessToken:  accessToken,
server/RefreshToken: plainRefresh,
server/ExpiresAt:    accessExp,
server/}, nil
}

func ticketStatusErrorMessage(st models.TicketStatus) string {
server/switch st {
server/case models.TicketUsed:
server/return "Этот талон уже использован"
server/case models.TicketExpired:
server/return "Срок действия талона истёк"
server/case models.TicketRevoked:
server/return "Этот талон отозван администратором"
server/default:
server/return "Талон недействителен"
server/}
}
