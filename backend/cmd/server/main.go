package main

import (
	"frontier/internal/bot"
	"frontier/internal/room"
	"log"
	"os"
	"strconv"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	delay, e := strconv.Atoi(os.Getenv("BOT_DELAY_MS"))
	if e != nil || delay < 0 || delay > 5000 {
		delay = 550
	}
	h := room.Hub{Choose: bot.Choose, Delay: time.Duration(delay) * time.Millisecond}
	stop := make(chan struct{})
	defer close(stop)
	go h.Run(stop)
	if err := h.App(os.Getenv("PUBLIC_ORIGIN")).Listen(os.Getenv("BIND_HOST") + ":" + port); err != nil {
		log.Fatal(err)
	}
}
