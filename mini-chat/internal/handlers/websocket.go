package handlers

import (
	"log"
	"net/http"

	"mini-chat/internal/auth"
	"mini-chat/internal/hub"
	"mini-chat/repository"

	"github.com/gorilla/websocket"
)

func WebSocketHandler(h *hub.Hub) http.HandlerFunc {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true // Valide origem em prod
		},
		EnableCompression: true,
	}
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		log.Printf("Token recebido: %s", token)
		if token == "" {
			http.Error(w, "Token JWT obrigatório", http.StatusUnauthorized)
			return
		}

		user, err := auth.ValidateToken(token)
		if err != nil {
			log.Printf("Erro na validação JWT: %v", err)
			log.Printf("Token inválido: %v", err)
			http.Error(w, "Token inválido", http.StatusUnauthorized)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("Upgrade error: %v", err)
			return
		}

		client := &hub.Client{
			Hub:  h,
			Conn: conn,
			Send: make(chan repository.Message, 256),
			User: user,
		}
		h.Register <- client

		go client.WritePump()
		go client.ReadPump()
	}
}
