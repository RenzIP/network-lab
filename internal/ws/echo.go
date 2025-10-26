package ws

import (
	"log"

	"github.com/gofiber/websocket/v2"
)

func Echo(c *websocket.Conn) {
	defer c.Close()
	for {
		mt, msg, err := c.ReadMessage()
		if err != nil { log.Println("ws read:", err); break }
		if err := c.WriteMessage(mt, msg); err != nil { log.Println("ws write:", err); break }
	}
}
