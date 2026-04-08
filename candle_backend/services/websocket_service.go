package services

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)
 
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var Clients = make(map[*websocket.Conn]bool)
var Broadcast = make(chan interface{})

func HandleWS(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("❌ WS upgrade error:", err)
		return
	}

	Clients[ws] = true
	log.Println("🔥 FE WebSocket Connected")

	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			delete(Clients, ws)
			ws.Close()
			log.Println("❌ FE Disconnected")
			break
		}
	}
}

func StartBroadcast() {
	for {
		msg := <-Broadcast
		for client := range Clients {
			client.WriteJSON(msg)
		}
	}
}
