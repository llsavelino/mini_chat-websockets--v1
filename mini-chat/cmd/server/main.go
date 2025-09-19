package main

import (
	"log"
	"net/http"

	"mini-chat/internal/handlers"
	"mini-chat/internal/hub"
)

func main() {
	hubInstance := hub.NewHub()
	go hubInstance.Run()

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/ws", handlers.WebSocketHandler(hubInstance))

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("ListenAndServe error: %v", err)
	}
}
