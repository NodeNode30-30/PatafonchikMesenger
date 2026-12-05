package handlers

import (
server/"context"
server/"database/sql"
server/"errors"
server/"net/http"
server/"time"

server/"patafonchik-server/internal/config"
server/"patafonchik-server/internal/db"
server/"patafonchik-server/internal/models"
)

// CreateSystemChannelTx создаёт официальный канал Public Patafonchik при первичной настройке.
func CreateSystemChannelTx(ctx context.Context, tx *sql.Tx, adminID string, now time.Time) error {
server/_, err := tx.ExecContext(ctx, `
server/INSERT INTO chats (id, type, title, is_system, created_by, created_at, updated_at)
server/VALUES (?, 'channel', ?, 1, ?, ?, ?)
server/ON CONFLICT(id) DO NOTHING
server/`, config.PublicChannelID, config.PublicChannelName, adminID, now, now)
server/if err != nil {
server/return err
server/}

server/_, err = tx.ExecContext(ctx, `
server/INSERT INTO chat_members (chat_id, user_id, role, is_pinned, is_archived, joined_at)
server/VALUES (?, ?, 'owner', 1, 0, ?)
server/ON CONFLICT(chat_id, user_id) DO NOTHING
server/`, config.PublicChannelID, adminID, now)
server/return err
}

// SubscribeToSystemChannelTx автоматически подписывает нового пользователя на канал Public Patafonchik.
func SubscribeToSystemChannelTx(ctx context.Context, tx *sql.Tx, userID string, now time.Time) error {
server/var exists int
server/if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM chats WHERE id = ?`, config.PublicChannelID).Scan(&exists); err != nil {
server/return err
server/}
server/if exists == 0 {
server/return nil
server/}

server/_, err := tx.ExecContext(ctx, `
server/INSERT INTO chat_members (chat_id, user_id, role, is_pinned, is_archived, joined_at)
server/VALUES (?, ?, 'member', 1, 0, ?)
server/ON CONFLICT(chat_id, user_id) DO NOTHING
server/`, config.PublicChannelID, userID, now)
server/return err
}

// EnforceSystemChannelPolicy проверяет жёсткие серверные ограничения для Public Patafonchik.
// Возвращает true, если действие заблокировано (ответ 403 уже отправлен).
func EnforceSystemChannelPolicy(ctx context.Context, store *db.Store, w http.ResponseWriter, chatID string, user *models.User, action string) bool {
server/isSys, err := store.IsSystemChannel(ctx, chatID)
server/if err != nil {
server/WriteError(w, http.StatusInternalServerError, "Ошибка проверки прав канала")
server/return true
server/}
server/if !isSys {
server/return false
server/}

server/switch action {
server/case "delete_chat", "unpin_chat", "archive_chat", "leave_chat":
server/WriteError(w, http.StatusForbidden, "Канал Public Patafonchik нельзя удалить, открепить, архивировать или покинуть")
server/return true
server/case "rename_chat", "post_message", "edit_channel":
server/if user.Role != models.RoleAdmin {
server/WriteError(w, http.StatusForbidden, "Только администратор может изменять канал Public Patafonchik и публиковать посты")
server/return true
server/}
server/return false
server/default:
server/return false
server/}
}

var ErrSystemChannelForbidden = errors.New("действие запрещено для системного канала")
