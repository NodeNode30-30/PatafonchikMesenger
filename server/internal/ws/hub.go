package ws

import (
server/"context"
server/"encoding/json"
server/"log"
server/"net/http"
server/"sync"
server/"time"

server/"github.com/coder/websocket"
)

type Event struct {
server/Type    string `json:"type"`
server/Payload any    `json:"payload"`
}

type Client struct {
server/UserID    string
server/SessionID string
server/Conn      *websocket.Conn
server/Send      chan []byte
server/hub       *Hub
server/closeOnce sync.Once
}

func (c *Client) Close(code websocket.StatusCode, reason string) {
server/c.closeOnce.Do(func() {
server/close(c.Send)
server/_ = c.Conn.Close(code, reason)
server/})
}

type Hub struct {
server/mu      sync.RWMutex
server/clients map[string]map[*Client]struct{} // userID -> set of clients
server/onPing  func(userID string)
}

func NewHub(onUserActivity func(userID string)) *Hub {
server/return &Hub{
server/clients: make(map[string]map[*Client]struct{}),
server/onPing:  onUserActivity,
server/}
}

func (h *Hub) IsOnline(userID string) bool {
server/h.mu.RLock()
server/defer h.mu.RUnlock()
server/set := h.clients[userID]
server/return len(set) > 0
}

func (h *Hub) OnlineCount() int {
server/h.mu.RLock()
server/defer h.mu.RUnlock()
server/return len(h.clients)
}

func (h *Hub) Register(c *Client) bool {
server/h.mu.Lock()
server/set, exists := h.clients[c.UserID]
server/if !exists {
server/set = make(map[*Client]struct{})
server/h.clients[c.UserID] = set
server/}
server/wasOffline := len(set) == 0
server/set[c] = struct{}{}
server/h.mu.Unlock()
server/return wasOffline
}

func (h *Hub) Unregister(c *Client) bool {
server/h.mu.Lock()
server/set, exists := h.clients[c.UserID]
server/becameOffline := false
server/if exists {
server/delete(set, c)
server/if len(set) == 0 {
server/delete(h.clients, c.UserID)
server/becameOffline = true
server/}
server/}
server/h.mu.Unlock()
server/return becameOffline
}

func (h *Hub) SendToUser(userID string, ev Event) {
server/data, err := json.Marshal(ev)
server/if err != nil {
server/return
server/}

server/h.mu.RLock()
server/set := h.clients[userID]
server/targets := make([]*Client, 0, len(set))
server/for c := range set {
server/targets = append(targets, c)
server/}
server/h.mu.RUnlock()

server/for _, c := range targets {
server/select {
server/case c.Send <- data:
server/default:
server/// Клиент слишком медленный — закрываем соединение, чтобы не копить память.
server/go c.Close(websocket.StatusPolicyViolation, "slow consumer")
server/}
server/}
}

func (h *Hub) BroadcastToUsers(userIDs []string, ev Event) {
server/data, err := json.Marshal(ev)
server/if err != nil {
server/return
server/}

server/h.mu.RLock()
server/targets := make([]*Client, 0, len(userIDs))
server/for _, uid := range userIDs {
server/for c := range h.clients[uid] {
server/targets = append(targets, c)
server/}
server/}
server/h.mu.RUnlock()

server/for _, c := range targets {
server/select {
server/case c.Send <- data:
server/default:
server/}
server/}
}

// KickUser мгновенно уведомляет о блокировке/выходе и закрывает все сокеты пользователя.
func (h *Hub) KickUser(userID string, reason string) {
server/ev := Event{
server/Type: "user.banned",
server/Payload: map[string]string{
server/"reason": reason,
server/},
server/}
server/data, _ := json.Marshal(ev)

server/h.mu.Lock()
server/set := h.clients[userID]
server/targets := make([]*Client, 0, len(set))
server/for c := range set {
server/targets = append(targets, c)
server/}
server/delete(h.clients, userID)
server/h.mu.Unlock()

server/for _, c := range targets {
server/ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
server/_ = c.Conn.Write(ctx, websocket.MessageText, data)
server/cancel()
server/c.Close(websocket.StatusPolicyViolation, reason)
server/}
}

func (h *Hub) KickSession(userID, sessionID string) {
server/h.mu.Lock()
server/set := h.clients[userID]
server/var targets []*Client
server/for c := range set {
server/if c.SessionID == sessionID {
server/targets = append(targets, c)
server/delete(set, c)
server/}
server/}
server/if len(set) == 0 {
server/delete(h.clients, userID)
server/}
server/h.mu.Unlock()

server/for _, c := range targets {
server/c.Close(websocket.StatusPolicyViolation, "session revoked")
server/}
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, userID, sessionID string, onIncoming func(userID string, raw []byte), onPresence func(userID string, online bool)) {
server/conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
server/InsecureSkipVerify: true, // Мобильные клиенты и Cloudflare Tunnel
server/})
server/if err != nil {
server/log.Printf("ws accept error: %v", err)
server/return
server/}
server/conn.SetReadLimit(64 * 1024)

server/client := &Client{
server/UserID:    userID,
server/SessionID: sessionID,
server/Conn:      conn,
server/Send:      make(chan []byte, 128),
server/hub:       h,
server/}

server/becameOnline := h.Register(client)
server/if becameOnline && onPresence != nil {
server/onPresence(userID, true)
server/}

server/ctx, cancel := context.WithCancel(r.Context())
server/defer cancel()

server/// Горутина записи + регулярный Ping для поддержания соединения через Cloudflare Tunnel.
server/go func() {
server/pingTicker := time.NewTicker(25 * time.Second)
server/defer pingTicker.Stop()

server/for {
server/select {
server/case msg, ok := <-client.Send:
server/if !ok {
server/return
server/}
server/wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
server/err := conn.Write(wctx, websocket.MessageText, msg)
server/wcancel()
server/if err != nil {
server/cancel()
server/return
server/}
server/case <-pingTicker.C:
server/pctx, pcancel := context.WithTimeout(ctx, 8*time.Second)
server/err := conn.Ping(pctx)
server/pcancel()
server/if err != nil {
server/cancel()
server/return
server/}
server/if h.onPing != nil {
server/h.onPing(userID)
server/}
server/case <-ctx.Done():
server/return
server/}
server/}
server/}()

server/// Цикл чтения
server/for {
server/_, data, err := conn.Read(ctx)
server/if err != nil {
server/break
server/}
server/if h.onPing != nil {
server/h.onPing(userID)
server/}
server/if onIncoming != nil {
server/onIncoming(userID, data)
server/}
server/}

server/becameOffline := h.Unregister(client)
server/client.Close(websocket.StatusNormalClosure, "closed")
server/if becameOffline && onPresence != nil {
server/onPresence(userID, false)
server/}
}
