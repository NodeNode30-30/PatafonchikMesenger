package models

import "time"

type UserRole string

const (
server/RoleAdmin UserRole = "admin"
server/RoleUser  UserRole = "user"
)

type User struct {
server/ID                  string     `json:"id"`
server/Username            string     `json:"username"`
server/DisplayName         string     `json:"display_name"`
server/PasswordHash        string     `json:"-"`
server/Role                UserRole   `json:"role"`
server/Bio                 string     `json:"bio"`
server/Birthday            *string    `json:"birthday,omitempty"`
server/AvatarURL           *string    `json:"avatar_url,omitempty"`
server/AvatarThumbURL      *string    `json:"avatar_thumb_url,omitempty"`
server/IsBanned            bool       `json:"is_banned"`
server/BannedAt            *time.Time `json:"banned_at,omitempty"`
server/BannedReason        *string    `json:"banned_reason,omitempty"`
server/RegisteredTicketID  *string    `json:"registered_ticket_id,omitempty"`
server/PrivacyLastSeen     string     `json:"privacy_last_seen"`
server/PrivacyAvatar       string     `json:"privacy_avatar"`
server/PrivacyReadReceipts bool       `json:"privacy_read_receipts"`
server/LastSeenAt          *time.Time `json:"last_seen_at,omitempty"`
server/IsOnline            bool       `json:"is_online"`
server/CreatedAt           time.Time  `json:"created_at"`
server/UpdatedAt           time.Time  `json:"updated_at"`
}

type Session struct {
server/ID               string     `json:"id"`
server/UserID           string     `json:"user_id"`
server/RefreshTokenHash string     `json:"-"`
server/DeviceName       string     `json:"device_name"`
server/IPAddress        string     `json:"ip_address"`
server/UserAgent        string     `json:"user_agent"`
server/ExpiresAt        time.Time  `json:"expires_at"`
server/RevokedAt        *time.Time `json:"revoked_at,omitempty"`
server/CreatedAt        time.Time  `json:"created_at"`
}

type TicketStatus string

const (
server/TicketActive  TicketStatus = "active"
server/TicketUsed    TicketStatus = "used"
server/TicketExpired TicketStatus = "expired"
server/TicketRevoked TicketStatus = "revoked"
)

type Ticket struct {
server/ID        string       `json:"id"`
server/Code      string       `json:"code"`
server/Note      string       `json:"note"`
server/MaxUses   int          `json:"max_uses"`
server/UsedCount int          `json:"used_count"`
server/ExpiresAt *time.Time   `json:"expires_at,omitempty"`
server/RevokedAt *time.Time   `json:"revoked_at,omitempty"`
server/CreatedBy string       `json:"created_by"`
server/CreatedAt time.Time    `json:"created_at"`
server/Status    TicketStatus `json:"status"`
}

func (t *Ticket) ComputeStatus(now time.Time) TicketStatus {
server/if t.RevokedAt != nil {
server/return TicketRevoked
server/}
server/if t.UsedCount >= t.MaxUses {
server/return TicketUsed
server/}
server/if t.ExpiresAt != nil && now.After(*t.ExpiresAt) {
server/return TicketExpired
server/}
server/return TicketActive
}

type ChatType string

const (
server/ChatPrivate ChatType = "private"
server/ChatGroup   ChatType = "group"
server/ChatChannel ChatType = "channel"
)

type Chat struct {
server/ID              string     `json:"id"`
server/Type            ChatType   `json:"type"`
server/Title           string     `json:"title"`
server/AvatarURL       *string    `json:"avatar_url,omitempty"`
server/AvatarThumbURL  *string    `json:"avatar_thumb_url,omitempty"`
server/IsSystem        bool       `json:"is_system"`
server/PinnedMessageID *string    `json:"pinned_message_id,omitempty"`
server/CreatedBy       string     `json:"created_by"`
server/CreatedAt       time.Time  `json:"created_at"`
server/UpdatedAt       time.Time  `json:"updated_at"`
}

type ChatMember struct {
server/ChatID            string     `json:"chat_id"`
server/UserID            string     `json:"user_id"`
server/Role              string     `json:"role"`
server/IsPinned          bool       `json:"is_pinned"`
server/IsArchived        bool       `json:"is_archived"`
server/MutedUntil        *time.Time `json:"muted_until,omitempty"`
server/LastReadMessageID *string    `json:"last_read_message_id,omitempty"`
server/JoinedAt          time.Time  `json:"joined_at"`
}

type AuthTokens struct {
server/AccessToken  string    `json:"access_token"`
server/RefreshToken string    `json:"refresh_token"`
server/ExpiresAt    time.Time `json:"expires_at"`
}
