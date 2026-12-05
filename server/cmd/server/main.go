package main

import (
server/"context"
server/"errors"
server/"log"
server/"net/http"
server/"os"
server/"os/signal"
server/"syscall"
server/"time"

server/"patafonchik-server/internal/auth"
server/"patafonchik-server/internal/config"
server/"patafonchik-server/internal/db"
server/"patafonchik-server/internal/handlers"
server/"patafonchik-server/internal/middleware"
server/"patafonchik-server/internal/ws"
)

func main() {
server/cfg, err := config.Load()
server/if err != nil {
server/log.Fatalf("Ошибка конфигурации: %v", err)
server/}

server/store, err := db.Open(cfg.DBPath)
server/if err != nil {
server/log.Fatalf("Ошибка открытия SQLite: %v", err)
server/}
server/defer store.Close()

server/hasAdmin, err := store.HasAdmin(context.Background())
server/if err != nil {
server/log.Fatalf("Ошибка проверки администратора: %v", err)
server/}
server/if !hasAdmin && cfg.SetupCode == "" {
server/log.Println("ВНИМАНИЕ: Администратор ещё не создан, а переменная SETUP_CODE не задана! Задайте SETUP_CODE перед первичной настройкой.")
server/}

server/authMgr := auth.NewManager(cfg.JWTSecret)
server/hub := ws.NewHub(func(userID string) {
server/ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
server/defer cancel()
server/_ = store.UpdateUserLastSeen(ctx, userID, time.Now().UTC())
server/})

server/mw := middleware.New(store, authMgr)
server/authHandler := handlers.NewAuthHandler(cfg, store, authMgr, hub)
server/ticketHandler := handlers.NewTicketHandler(store)

server/mux := http.NewServeMux()

server/// Проверка работоспособности
server/mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
server/handlers.WriteJSON(w, http.StatusOK, map[string]any{
server/"status":  "ok",
server/"version": config.AppVersion,
server/})
server/})

server/// Авторизация и первичная настройка
server/mux.HandleFunc("GET /api/v1/auth/status", authHandler.Status)
server/mux.HandleFunc("POST /api/v1/auth/setup", authHandler.Setup)
server/mux.HandleFunc("POST /api/v1/auth/ticket/check", authHandler.CheckTicket)
server/mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
server/mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
server/mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
server/mux.Handle("POST /api/v1/auth/logout", mw.RequireAuth(http.HandlerFunc(authHandler.Logout)))
server/mux.Handle("POST /api/v1/auth/password", mw.RequireAuth(http.HandlerFunc(authHandler.ChangePassword)))

server/// Талоны (только админ)
server/mux.Handle("POST /api/v1/tickets", mw.RequireAdmin(http.HandlerFunc(ticketHandler.Create)))
server/mux.Handle("GET /api/v1/tickets", mw.RequireAdmin(http.HandlerFunc(ticketHandler.List)))
server/mux.Handle("POST /api/v1/tickets/{id}/revoke", mw.RequireAdmin(http.HandlerFunc(ticketHandler.Revoke)))

server/// WebSocket (токен проверяется через mw.RequireAuth)
server/mux.Handle("GET /ws", mw.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
server/user, ok := middleware.UserFromContext(r.Context())
server/if !ok {
server/return
server/}
server/sessionID := middleware.SessionIDFromContext(r.Context())
server/hub.ServeWS(w, r, user.ID, sessionID, nil, nil)
server/})))

server/rootHandler := mw.RecoverAndLog(mw.SecurityHeadersAndCORS(mux))

server/srv := &http.Server{
server/Addr:              ":" + cfg.Port,
server/Handler:           rootHandler,
server/ReadHeaderTimeout: 10 * time.Second,
server/}

server/go func() {
server/log.Printf("Patafonchik Server v%s запущен на :%s (DATA_DIR=%s)", config.AppVersion, cfg.Port, cfg.DataDir)
server/if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
server/log.Fatalf("Ошибка HTTP-сервера: %v", err)
server/}
server/}()

server/stop := make(chan os.Signal, 1)
server/signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
server/<-stop

server/log.Println("Останавливаем сервер...")
server/ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
server/defer cancel()
server/if err := srv.Shutdown(ctx); err != nil {
server/log.Printf("Ошибка graceful shutdown: %v", err)
server/}
server/log.Println("Сервер остановлен.")
}
