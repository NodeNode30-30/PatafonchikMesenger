package handlers

import (
server/"encoding/json"
server/"net/http"
server/"regexp"
server/"strings"
server/"unicode/utf8"
)

var (
server/usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,24}$`)
server/ticketRegex   = regexp.MustCompile(`^PATA-[A-HJ-KM-NP-Z2-9]{4}-[A-HJ-KM-NP-Z2-9]{4}$`)
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
server/w.Header().Set("Content-Type", "application/json; charset=utf-8")
server/w.WriteHeader(status)
server/_ = json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, status int, message string) {
server/WriteJSON(w, status, map[string]string{
server/"error": message,
server/})
}

func DecodeJSON(r *http.Request, dst any) error {
server/dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)) // 1 МБ для JSON
server/dec.DisallowUnknownFields()
server/return dec.Decode(dst)
}

func ValidateUsername(username string) (string, string) {
server/clean := strings.TrimSpace(strings.TrimPrefix(username, "@"))
server/if !usernameRegex.MatchString(clean) {
server/return "", "Логин должен содержать от 3 до 24 символов: латиница, цифры или _"
server/}
server/return clean, ""
}

func ValidateDisplayName(name string) (string, string) {
server/clean := strings.TrimSpace(name)
server/length := utf8.RuneCountInString(clean)
server/if length < 2 || length > 32 {
server/return "", "Имя должно содержать от 2 до 32 символов"
server/}
server/return clean, ""
}

func ValidatePassword(password string) string {
server/length := utf8.RuneCountInString(password)
server/if length < 8 || length > 128 {
server/return "Пароль должен содержать от 8 до 128 символов"
server/}
server/return ""
}

func NormalizeTicketCode(code string) (string, bool) {
server/clean := strings.ToUpper(strings.TrimSpace(code))
server/return clean, ticketRegex.MatchString(clean)
}
