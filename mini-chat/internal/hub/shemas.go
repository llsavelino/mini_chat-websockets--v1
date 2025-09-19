package hub

import (
	"mini-chat/repository"
	"sync"

	"github.com/gorilla/websocket"
)

type Hub struct {
	Clients    map[*Client]bool
	Broadcast  chan repository.Message
	Register   chan *Client
	Unregister chan *Client
	mu         sync.Mutex
}

type Client struct {
	Hub  *Hub
	Conn *websocket.Conn
	Send chan repository.Message
	User string
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan repository.Message),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}
