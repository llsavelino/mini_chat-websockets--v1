package hub

import (
	"log"
	"mini-chat/repository"
	"time"

	"github.com/gorilla/websocket"
)

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()
	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	for {
		var msgContent struct {
			Content string `json:"message"`
		}
		err := c.Conn.ReadJSON(&msgContent)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Unexpected close error: %v", err)
			}
			break
		}
		msg := repository.Message{
			User:    c.User,
			Content: msgContent.Content,
		}
		c.Hub.Broadcast <- msg
	}
}
