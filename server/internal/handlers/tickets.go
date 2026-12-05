package handlers

import (
server/"context"
server/"database/sql"
server/"net/http"
server/"strings"
server/"time"

server/"github.com/google/uuid"

server/"patafonchik-server/internal/auth"
server/"patafonchik-server/internal/db"
server/"patafonchik-server/internal/middleware"
server/"patafonchik-server/internal/models"
)

type TicketHandler struct {
server/Store *db.Store
}

func NewTicketHandler(store *db.Store) *TicketHandler {
server/return &TicketHandler{Store: store}
}

type createTicketRequest struct {
server/Note           string `json:"note"`
server/MaxUses        int    `json:"max_uses"`
server/ExpiresInHours *int   `json:"expires_in_hours"`
}

func (h *TicketHandler) Create(w http.ResponseWriter, r *http.Request) {
server/admin, ok := middleware.UserFromContext(r.Context())
server/if !ok {
server/WriteError(w, http.StatusUnauthorized, "Требуется авторизация")
server/return
server/}

server/var req createTicketRequest
server/if err := DecodeJSON(r, &req); err != nil {
server/WriteError(w, http.StatusBadRequest, "Некорректный формат запроса")
server/return
server/}

server/maxUses := req.MaxUses
server/if maxUses <= 0 {
server/maxUses = 1
server/}
server/if maxUses > 1000 {
server/WriteError(w, http.StatusBadRequest, "Максимум использований не может превышать 1000")
server/return
server/}

server/note := strings.TrimSpace(req.Note)
server/if len([]rune(note)) > 120 {
server/WriteError(w, http.StatusBadRequest, "Заметка не должна превышать 120 символов")
server/return
server/}

server/now := time.Now().UTC()
server/var expiresAt *time.Time
server/if req.ExpiresInHours != nil && *req.ExpiresInHours > 0 {
server/t := now.Add(time.Duration(*req.ExpiresInHours) * time.Hour)
server/expiresAt = &t
server/}

server/var code string
server/for i := 0; i < 10; i++ {
server/c, err := auth.GenerateTicketCode()
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка генерации талона")
server/return
server/}
server/var exists int
server/_ = h.Store.SQL.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM tickets WHERE code = ?`, c).Scan(&exists)
server/if exists == 0 {
server/code = c
server/break
server/}
server/}
server/if code == "" {
server/WriteError(w, http.StatusInternalServerError, "Не удалось сгенерировать уникальный код талона")
server/return
server/}

server/ticketID := uuid.NewString()
server/_, err := h.Store.SQL.ExecContext(r.Context(), `
server/INSERT INTO tickets (id, code, note, max_uses, used_count, expires_at, created_by, created_at)
server/VALUES (?, ?, ?, ?, 0, ?, ?, ?)
server/`, ticketID, code, note, maxUses, expiresAt, admin.ID, now)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка сохранения талона")
server/return
server/}

server/ticket := models.Ticket{
server/ID:        ticketID,
server/Code:      code,
server/Note:      note,
server/MaxUses:   maxUses,
server/UsedCount: 0,
server/ExpiresAt: expiresAt,
server/CreatedBy: admin.ID,
server/CreatedAt: now,
server/Status:    models.TicketActive,
server/}
server/WriteJSON(w, http.StatusCreated, ticket)
}

func (h *TicketHandler) List(w http.ResponseWriter, r *http.Request) {
server/statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))

server/rows, err := h.Store.SQL.QueryContext(r.Context(), `
server/SELECT id, code, note, max_uses, used_count, expires_at, revoked_at, created_by, created_at
server/FROM tickets
server/ORDER BY created_at DESC
server/`)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка получения списка талонов")
server/return
server/}
server/defer rows.Close()

server/now := time.Now().UTC()
server/tickets := make([]models.Ticket, 0)
server/for rows.Next() {
server/t, err := scanTicket(rows)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка чтения талона")
server/return
server/}
server/t.Status = t.ComputeStatus(now)
server/if statusFilter != "" && statusFilter != "all" && string(t.Status) != statusFilter {
server/continue
server/}
server/tickets = append(tickets, *t)
server/}

server/WriteJSON(w, http.StatusOK, map[string]any{
server/"tickets": tickets,
server/})
}

func (h *TicketHandler) Revoke(w http.ResponseWriter, r *http.Request) {
server/id := r.PathValue("id")
server/if id == "" {
server/WriteError(w, http.StatusBadRequest, "Не указан ID талона")
server/return
server/}

server/now := time.Now().UTC()
server/res, err := h.Store.SQL.ExecContext(r.Context(), `
server/UPDATE tickets SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL
server/`, now, id)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка отзыва талона")
server/return
server/}
server/affected, _ := res.RowsAffected()
server/if affected == 0 {
server/WriteError(w, http.StatusNotFound, "Активный талон не найден")
server/return
server/}

server/WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type sqlQueryer interface {
server/QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func getTicketByCode(ctx context.Context, q sqlQueryer, code string) (*models.Ticket, error) {
server/row := q.QueryRowContext(ctx, `
server/SELECT id, code, note, max_uses, used_count, expires_at, revoked_at, created_by, created_at
server/FROM tickets
server/WHERE code = ? COLLATE NOCASE
server/`, code)
server/return scanTicket(row)
}

func getTicketByCodeTx(ctx context.Context, tx *sql.Tx, code string) (*models.Ticket, error) {
server/return getTicketByCode(ctx, tx, code)
}

type ticketScanner interface {
server/Scan(dest ...any) error
}

func scanTicket(row ticketScanner) (*models.Ticket, error) {
server/var t models.Ticket
server/var expiresAt, revokedAt sql.NullTime
server/err := row.Scan(
server/&t.ID, &t.Code, &t.Note, &t.MaxUses, &t.UsedCount,
server/&expiresAt, &revokedAt, &t.CreatedBy, &t.CreatedAt,
server/)
server/if err != nil {
server/return nil, err
server/}
server/if expiresAt.Valid {
server/t.ExpiresAt = &expiresAt.Time
server/}
server/if revokedAt.Valid {
server/t.RevokedAt = &revokedAt.Time
server/}
server/t.Status = t.ComputeStatus(time.Now().UTC())
server/return &t, nil
}
