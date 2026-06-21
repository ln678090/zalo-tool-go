package main

import (
	"log"
	"net/http"

	"zalo-bot/config"
	"zalo-bot/internal/handler"
	"zalo-bot/internal/middleware"
	"zalo-bot/internal/session"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	//sentry.Init(cfg.SentryDSN)

	store, err := session.NewStone(cfg.RedisURL)
	if err != nil {
		log.Fatal("Redis error:", err)
	}

	h, err := handler.New(store, cfg.Secret)
	if err != nil {
		log.Fatal("Zalo login error:", err)
	}

	h.StartDailyLoginCheck()

	auth := middleware.RequireSecret(cfg.Secret)
	mux := http.NewServeMux()

	mux.HandleFunc("/health", h.Health)
	mux.Handle("/login-qr", auth(http.HandlerFunc(h.LoginQR)))
	mux.Handle("/groups", auth(http.HandlerFunc(h.GetGroups)))
	mux.Handle("/groups/search", auth(http.HandlerFunc(h.SearchGroups)))
	mux.Handle("/send-text-to-group", auth(http.HandlerFunc(h.SendTextToGroup)))
	mux.Handle("/send-text-to-user", auth(http.HandlerFunc(h.SendTextToUser)))
	mux.Handle("/send-image-to-group", auth(http.HandlerFunc(h.SendImageToGroup)))
	mux.Handle("/send-image-to-user", auth(http.HandlerFunc(h.SendImageToUser)))
	mux.HandleFunc("/groups/raw", h.GetGroupsRaw)
	mux.HandleFunc("/login-qr/page", h.LoginQRPage)
	mux.HandleFunc("/groups/info", h.GetGroupsWithInfo)
	log.Println("Server  run :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}
