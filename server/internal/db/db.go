package db

import (
server/"context"
server/"database/sql"
server/"errors"
server/"fmt"
server/"time"

server/_ "modernc.org/sqlite"

server/"patafonchik-server/internal/config"
server/"patafonchik-server/internal/models"
)

type Store struct {
server/SQL *sql.DB
}

func Open(dbPath string) (*Store, error) {
server/dsn := fmt.Sprintf(
server/"file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)",
server/dbPath,
server/)
server/sqlDB, err := sql.Open("sqlite", dsn)
server/if err != nil {
server/return nil, err
server/}

server/// Одно открытое соединение исключает ошибки SQLITE_BUSY на слабом мобильном CPU.
server/sqlDB.SetMaxOpenConns(1)
server/sqlDB.SetMaxIdleConns(1)
server/sqlDB.SetConnMaxLifetime(0)

server/ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
server/defer cancel()
server/if err := sqlDB.PingContext(ctx); err != nil {
server/_ = sqlDB.Close()
server/return nil, err
server/}

server/pragmas := []string{
server/"PRAGMA journal_mode = WAL;",
server/"PRAGMA foreign_keys = ON;",
server/"PRAGMA busy_timeout = 5000;",
server/"PRAGMA synchronous = NORMAL;",
server/}
server/for _, p := range pragmas {
server/if _, err := sqlDB.ExecContext(ctx, p); err != nil {
server/_ = sqlDB.Close()
server/return nil, err
server/}
server/}

server/store := &Store{SQL: sqlDB}
server/if err := store.Migrate(ctx); err != nil {
server/_ = sqlDB.Close()
server/return nil, err
server/}
server/return store, nil
}

func (s *Store) Close() error {
server/return s.SQL.Close()
}

func (s *Store) Migrate(ctx context.Context) error {
server/schema := `
CREATE TABLE IF NOT EXISTS users (
server/id TEXT PRIMARY KEY,
server/username TEXT NOT NULL UNIQUE COLLATE NOCASE,
server/display_name TEXT NOT NULL,
server/password_hash TEXT NOT NULL,
server/role TEXT NOT NULL DEFAULT 'user' CHECK(role IN ('admin', 'user')),
server/bio TEXT NOT NULL DEFAULT '',
server/birthday TEXT,
server/avatar_url TEXT,
server/avatar_thumb_url TEXT,
server/is_banned INTEGER NOT NULL DEFAULT 0,
server/banned_at DATETIME,
server/banned_reason TEXT,
server/registered_ticket_id TEXT,
server/privacy_last_seen TEXT NOT NULL DEFAULT 'everyone' CHECK(privacy_last_seen IN ('everyone', 'nobody')),
server/privacy_avatar TEXT NOT NULL DEFAULT 'everyone' CHECK(privacy_avatar IN ('everyone', 'contacts')),
server/privacy_read_receipts INTEGER NOT NULL DEFAULT 1,
server/last_seen_at DATETIME,
server/created_at DATETIME NOT NULL,
server/updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
server/id TEXT PRIMARY KEY,
server/user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/refresh_token_hash TEXT NOT NULL UNIQUE,
server/device_name TEXT NOT NULL DEFAULT '',
server/ip_address TEXT NOT NULL DEFAULT '',
server/user_agent TEXT NOT NULL DEFAULT '',
server/expires_at DATETIME NOT NULL,
server/revoked_at DATETIME,
server/created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS tickets (
server/id TEXT PRIMARY KEY,
server/code TEXT NOT NULL UNIQUE COLLATE NOCASE,
server/note TEXT NOT NULL DEFAULT '',
server/max_uses INTEGER NOT NULL DEFAULT 1,
server/used_count INTEGER NOT NULL DEFAULT 0,
server/expires_at DATETIME,
server/revoked_at DATETIME,
server/created_by TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS chats (
server/id TEXT PRIMARY KEY,
server/type TEXT NOT NULL CHECK(type IN ('private', 'group', 'channel')),
server/title TEXT NOT NULL DEFAULT '',
server/avatar_url TEXT,
server/avatar_thumb_url TEXT,
server/is_system INTEGER NOT NULL DEFAULT 0,
server/pinned_message_id TEXT,
server/created_by TEXT NOT NULL REFERENCES users(id),
server/created_at DATETIME NOT NULL,
server/updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS chat_members (
server/chat_id TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
server/user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/role TEXT NOT NULL DEFAULT 'member' CHECK(role IN ('owner', 'admin', 'member')),
server/is_pinned INTEGER NOT NULL DEFAULT 0,
server/is_archived INTEGER NOT NULL DEFAULT 0,
server/muted_until DATETIME,
server/last_read_message_id TEXT,
server/joined_at DATETIME NOT NULL,
server/PRIMARY KEY (chat_id, user_id)
);

CREATE TABLE IF NOT EXISTS messages (
server/id TEXT PRIMARY KEY,
server/chat_id TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
server/sender_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/reply_to_id TEXT,
server/forwarded_from_id TEXT,
server/type TEXT NOT NULL CHECK(type IN ('text', 'image', 'file', 'voice', 'circle', 'video', 'system', 'post')),
server/content TEXT NOT NULL DEFAULT '',
server/formatted_entities TEXT NOT NULL DEFAULT '[]',
server/views_count INTEGER NOT NULL DEFAULT 0,
server/is_edited INTEGER NOT NULL DEFAULT 0,
server/edited_at DATETIME,
server/deleted_for_all INTEGER NOT NULL DEFAULT 0,
server/scheduled_at DATETIME,
server/published_at DATETIME,
server/client_msg_id TEXT,
server/created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS message_hidden (
server/message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
server/user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/PRIMARY KEY (message_id, user_id)
);

CREATE TABLE IF NOT EXISTS attachments (
server/id TEXT PRIMARY KEY,
server/message_id TEXT REFERENCES messages(id) ON DELETE CASCADE,
server/uploader_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/file_type TEXT NOT NULL CHECK(file_type IN ('image', 'file', 'voice', 'circle', 'video', 'avatar')),
server/original_name TEXT NOT NULL,
server/mime_type TEXT NOT NULL,
server/size_bytes INTEGER NOT NULL,
server/storage_path TEXT NOT NULL,
server/thumb_path TEXT,
server/width INTEGER,
server/height INTEGER,
server/duration_ms INTEGER,
server/waveform TEXT,
server/created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS reactions (
server/message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
server/user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/emoji TEXT NOT NULL,
server/created_at DATETIME NOT NULL,
server/PRIMARY KEY (message_id, user_id, emoji)
);

CREATE TABLE IF NOT EXISTS reads (
server/message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
server/user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/read_at DATETIME NOT NULL,
server/PRIMARY KEY (message_id, user_id)
);

CREATE TABLE IF NOT EXISTS channel_post_views (
server/message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
server/user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/viewed_at DATETIME NOT NULL,
server/PRIMARY KEY (message_id, user_id)
);

CREATE TABLE IF NOT EXISTS blocked_users (
server/blocker_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/blocked_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
server/created_at DATETIME NOT NULL,
server/PRIMARY KEY (blocker_id, blocked_id)
);

CREATE INDEX IF NOT EXISTS idx_messages_chat_created ON messages(chat_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_messages_client_id ON messages(sender_id, client_msg_id);
CREATE INDEX IF NOT EXISTS idx_chat_members_user ON chat_members(user_id, chat_id);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_token_hash ON sessions(refresh_token_hash);
CREATE INDEX IF NOT EXISTS idx_tickets_code ON tickets(code);
CREATE INDEX IF NOT EXISTS idx_attachments_message ON attachments(message_id);
CREATE INDEX IF NOT EXISTS idx_reads_message ON reads(message_id);
`
server/_, err := s.SQL.ExecContext(ctx, schema)
server/return err
}

func (s *Store) HasAdmin(ctx context.Context) (bool, error) {
server/var count int
server/err := s.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&count)
server/if err != nil {
server/return false, err
server/}
server/return count > 0, nil
}

func (s *Store) GetUserByID(ctx context.Context, id string) (*models.User, error) {
server/row := s.SQL.QueryRowContext(ctx, `
server/SELECT id, username, display_name, password_hash, role, bio, birthday,
server/       avatar_url, avatar_thumb_url, is_banned, banned_at, banned_reason,
server/       registered_ticket_id, privacy_last_seen, privacy_avatar,
server/       privacy_read_receipts, last_seen_at, created_at, updated_at
server/FROM users
server/WHERE id = ?
server/`, id)
server/return scanUser(row)
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
server/row := s.SQL.QueryRowContext(ctx, `
server/SELECT id, username, display_name, password_hash, role, bio, birthday,
server/       avatar_url, avatar_thumb_url, is_banned, banned_at, banned_reason,
server/       registered_ticket_id, privacy_last_seen, privacy_avatar,
server/       privacy_read_receipts, last_seen_at, created_at, updated_at
server/FROM users
server/WHERE username = ? COLLATE NOCASE
server/`, username)
server/return scanUser(row)
}

func (s *Store) GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error) {
server/var sess models.Session
server/var revokedAt sql.NullTime
server/err := s.SQL.QueryRowContext(ctx, `
server/SELECT id, user_id, refresh_token_hash, device_name, ip_address, user_agent,
server/       expires_at, revoked_at, created_at
server/FROM sessions
server/WHERE id = ?
server/`, sessionID).Scan(
server/&sess.ID, &sess.UserID, &sess.RefreshTokenHash, &sess.DeviceName,
server/&sess.IPAddress, &sess.UserAgent, &sess.ExpiresAt, &revokedAt, &sess.CreatedAt,
server/)
server/if err != nil {
server/return nil, err
server/}
server/if revokedAt.Valid {
server/sess.RevokedAt = &revokedAt.Time
server/}
server/return &sess, nil
}

func (s *Store) GetSessionByRefreshHash(ctx context.Context, hash string) (*models.Session, error) {
server/var sess models.Session
server/var revokedAt sql.NullTime
server/err := s.SQL.QueryRowContext(ctx, `
server/SELECT id, user_id, refresh_token_hash, device_name, ip_address, user_agent,
server/       expires_at, revoked_at, created_at
server/FROM sessions
server/WHERE refresh_token_hash = ?
server/`, hash).Scan(
server/&sess.ID, &sess.UserID, &sess.RefreshTokenHash, &sess.DeviceName,
server/&sess.IPAddress, &sess.UserAgent, &sess.ExpiresAt, &revokedAt, &sess.CreatedAt,
server/)
server/if err != nil {
server/return nil, err
server/}
server/if revokedAt.Valid {
server/sess.RevokedAt = &revokedAt.Time
server/}
server/return &sess, nil
}

func (s *Store) UpdateUserLastSeen(ctx context.Context, userID string, t time.Time) error {
server/_, err := s.SQL.ExecContext(ctx, `UPDATE users SET last_seen_at = ? WHERE id = ?`, t, userID)
server/return err
}

func (s *Store) IsSystemChannel(ctx context.Context, chatID string) (bool, error) {
server/if chatID == config.PublicChannelID {
server/return true, nil
server/}
server/var isSystem int
server/err := s.SQL.QueryRowContext(ctx, `SELECT is_system FROM chats WHERE id = ?`, chatID).Scan(&isSystem)
server/if errors.Is(err, sql.ErrNoRows) {
server/return false, nil
server/}
server/if err != nil {
server/return false, err
server/}
server/return isSystem == 1, nil
}

type scanner interface {
server/Scan(dest ...any) error
}

func scanUser(row scanner) (*models.User, error) {
server/var u models.User
server/var birthday, avatarURL, avatarThumbURL, bannedReason, regTicketID sql.NullString
server/var bannedAt, lastSeenAt sql.NullTime
server/var isBanned, readReceipts int

server/err := row.Scan(
server/&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.Role, &u.Bio,
server/&birthday, &avatarURL, &avatarThumbURL, &isBanned, &bannedAt, &bannedReason,
server/&regTicketID, &u.PrivacyLastSeen, &u.PrivacyAvatar, &readReceipts,
server/&lastSeenAt, &u.CreatedAt, &u.UpdatedAt,
server/)
server/if err != nil {
server/return nil, err
server/}
server/u.IsBanned = isBanned == 1
server/u.PrivacyReadReceipts = readReceipts == 1
server/if birthday.Valid {
server/u.Birthday = &birthday.String
server/}
server/if avatarURL.Valid {
server/u.AvatarURL = &avatarURL.String
server/}
server/if avatarThumbURL.Valid {
server/u.AvatarThumbURL = &avatarThumbURL.String
server/}
server/if bannedReason.Valid {
server/u.BannedReason = &bannedReason.String
server/}
server/if regTicketID.Valid {
server/u.RegisteredTicketID = &regTicketID.String
server/}
server/if bannedAt.Valid {
server/u.BannedAt = &bannedAt.Time
server/}
server/if lastSeenAt.Valid {
server/u.LastSeenAt = &lastSeenAt.Time
server/}
server/return &u, nil
}
