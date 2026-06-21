package middleware

import (
	"log"

	"github.com/getsentry/sentry-go"
)

func Init(dsn string) {
	if dsn == "" {
		return
	}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn: dsn,
	}); err != nil {
		log.Println("sentry init error:", err)
	}
}
