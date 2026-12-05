package middleware

import (
server/"context"
server/"database/sql"
server/"errors"
server/"log"
server/"net"
server/"net/http"
server/"strings"
server/"time"

server/"patafonchik-server/internal/auth"
server/"patafonchik-server/internal/db"
server/"patafonchik-server/internal/models"
)

type contextKey string

const (
server/ctxUserKey    contextKey = "auth_user"
server/ctxSessionKey contextKey = "auth_session_id"
)

type Middleware struct {
server/Store       *db.Store
server/AuthManager *auth.Manager
}

func New(store *db.Store, authMgr *auth.Manager) *Middleware {
server/return &Middleware{
server/Store:       store,
server/AuthManager: authMgr,
server/}
}

func UserFromContext(ctx context.Context) (*models.User, bool) {
server/u, ok := ctx.Value(ctxUserKey).(*models.User)
server/return u, ok
}

func SessionIDFromContext(ctx context.Context) string {
server/s, _ := ctx.Value(ctxSessionKey).(string)
server/return s
}

func ClientIP(r *http.Request) string {
server/if cfIP := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cfIP != "" {
server/return cfIP
server/}
server/if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
server/parts := strings.Split(xff, ",")
server/if len(parts) > 0 {
server/return strings.TrimSpace(parts[0])
server/}
server/}
server/host, _, err := net.SplitHostPort(r.RemoteAddr)
server/if err == nil && host != "" {
server/return host
server/}
server/return r.RemoteAddr
}

func (m *Middleware) SecurityHeadersAndCORS(next http.Handler) http.Handler {
server/return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
server/// CORS закрыт: браузерные кросс-доменные запросы не разрешаются.
server/w.Header().Set("X-Content-Type-Options", "nosniff")
server/w.Header().Set("X-Frame-Options", "DENY")
server/w.Header().Set("Cache-Control", "no-store")
server/if r.Method == http.MethodOptions {
server/http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
server/return
server/}
server/next.ServeHTTP(w, r)
server/})
}

func (m *Middleware) RecoverAndLog(next http.Handler) http.Handler {
server/return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
server/start := time.Now()
server/defer func() {
server/if rec := recover(); rec != nil {
server/log.Printf("[PANIC] %s %s: %v", r.Method, r.URL.Path, rec)
server/writeJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
server/}
server/}()

server/sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
server/next.ServeHTTP(sw, r)

server/// Логируем только метод, путь (без query-параметров, чтобы токен из /ws?token= не попал в логи), статус и время.
server/log.Printf("%s %s -> %d (%s) ip=%s", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond), ClientIP(r))
server/})
}

func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
server/return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
server/tokenStr := extractBearerToken(r)
server/if tokenStr == "" {
server/writeJSONError(w, http.StatusUnauthorized, "Требуется авторизация")
server/return
server/}

server/claims, err := m.AuthManager.ParseAccessToken(tokenStr)
server/if err != nil {
server/writeJSONError(w, http.StatusUnauthorized, "Сессия истекла или недействительна")
server/return
server/}

server/sess, err := m.Store.GetSessionByID(r.Context(), claims.SessionID)
server/if err != nil {
server/writeJSONError(w, http.StatusUnauthorized, "Сессия не найдена")
server/return
server/}
server/if sess.RevokedAt != nil || time.Now().UTC().After(sess.ExpiresAt) {
server/writeJSONError(w, http.StatusUnauthorized, "Сессия завершена")
server/return
server/}

server/user, err := m.Store.GetUserByID(r.Context(), claims.UserID)
server/if err != nil {
server/if errors.Is(err, sql.ErrNoRows) {
server/writeJSONError(w, http.StatusUnauthorized, "Пользователь не найден")
server/return
server/}
server/writeJSONError(w, http.StatusInternalServerError, "Ошибка проверки пользователя")
server/return
server/}
server/if user.IsBanned {
server/writeJSONError(w, http.StatusForbidden, "Аккаунт заблокирован администратором")
server/return
server/}

server/ctx := context.WithValue(r.Context(), ctxUserKey, user)
server/ctx = context.WithValue(ctx, ctxSessionKey, claims.SessionID)
server/next.ServeHTTP(w, r.WithContext(ctx))
server/})
}

func (m *Middleware) RequireAdmin(next http.Handler) http.Handler {
server/return m.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
server/user, ok := UserFromContext(r.Context())
server/if !ok || user.Role != models.RoleAdmin {
server/writeJSONError(w, http.StatusForbidden, "Доступ разрешён только администратору")
server/return
server/}
server/next.ServeHTTP(w, r)
server/}))
}

func extractBearerToken(r *http.Request) string {
server/authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
server/if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
server/return strings.TrimSpace(authHeader[7:])
server/}
server/// Для WebSocket и защищённого скачивания медиа при необходимости поддерживаем ?token=
server/if q := strings.TrimSpace(r.URL.Query().Get("token")); q != "" {
server/return q
server/}
server/return ""
}

type statusWriter struct {
server/http.ResponseWriter
server/status int
}

func (s *statusWriter) WriteHeader(code int) {
server/s.status = code
server/s.ResponseWriter.WriteHeader(code)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
server/w.Header().Set("Content-Type", "application/json; charset=utf-8")
server/w.WriteHeader(status)
server/_, _ = w.Write([]byte(`{"error":"` + escapeJSON(msg) + `"}`))
}

func escapeJSON(s string) string {
server/s = strings.ReplaceAll(s, `\`, `\\`)
server/s = strings.ReplaceAll(s, `"`, `\"`)
server/return s
}
