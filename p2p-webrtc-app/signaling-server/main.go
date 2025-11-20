// SPDX-FileCopyrightText: 2023 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

// signaling-server is a WebSocket-based signaling server for P2P WebRTC connections
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	addr     = flag.String("addr", ":8080", "http service address")
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	// Room management
	roomsLock sync.RWMutex
	rooms     = make(map[string]*Room)
)

type Message struct {
	Event  string `json:"event"`
	Data   string `json:"data"`
	RoomID string `json:"roomId,omitempty"`
	Role   string `json:"role,omitempty"` // "sender" or "receiver"
}

type Client struct {
	conn   *websocket.Conn
	roomID string
	role   string // "sender" or "receiver"
	mu     sync.Mutex
}

type Room struct {
	id       string
	sender   *Client
	receiver *Client
	mu       sync.RWMutex
}

func (c *Client) WriteJSON(v interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn.WriteJSON(v)
}

func main() {
	flag.Parse()

	http.HandleFunc("/ws", websocketHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Signaling Server Running\n")
		fmt.Fprintf(w, "Active Rooms: %d\n", len(rooms))
	})

	log.Printf("Signaling server starting on %s", *addr)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func websocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Failed to upgrade connection:", err)
		return
	}

	client := &Client{
		conn: conn,
	}

	defer func() {
		log.Printf("Client disconnected: RoomID=%s, Role=%s", client.roomID, client.role)
		removeClientFromRoom(client)
		conn.Close()
	}()

	log.Println("New client connected")

	// Message handling loop
	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		log.Printf("Received message: Event=%s, RoomID=%s, Role=%s", msg.Event, msg.RoomID, msg.Role)

		switch msg.Event {
		case "join":
			handleJoin(client, &msg)

		case "offer":
			handleOffer(client, &msg)

		case "answer":
			handleAnswer(client, &msg)

		case "candidate":
			handleCandidate(client, &msg)

		default:
			log.Printf("Unknown event: %s", msg.Event)
		}
	}
}

func handleJoin(client *Client, msg *Message) {
	if msg.RoomID == "" {
		log.Println("Join failed: empty room ID")
		client.WriteJSON(Message{Event: "error", Data: "Room ID required"})
		return
	}

	if msg.Role != "sender" && msg.Role != "receiver" {
		log.Println("Join failed: invalid role")
		client.WriteJSON(Message{Event: "error", Data: "Role must be 'sender' or 'receiver'"})
		return
	}

	client.roomID = msg.RoomID
	client.role = msg.Role

	roomsLock.Lock()
	room, exists := rooms[msg.RoomID]
	if !exists {
		room = &Room{id: msg.RoomID}
		rooms[msg.RoomID] = room
		log.Printf("Created new room: %s", msg.RoomID)
	}
	roomsLock.Unlock()

	room.mu.Lock()
	defer room.mu.Unlock()

	if msg.Role == "sender" {
		if room.sender != nil {
			log.Printf("Room %s already has a sender", msg.RoomID)
			client.WriteJSON(Message{Event: "error", Data: "Room already has a sender"})
			return
		}
		room.sender = client
		log.Printf("Sender joined room: %s", msg.RoomID)
	} else {
		if room.receiver != nil {
			log.Printf("Room %s already has a receiver", msg.RoomID)
			client.WriteJSON(Message{Event: "error", Data: "Room already has a receiver"})
			return
		}
		room.receiver = client
		log.Printf("Receiver joined room: %s", msg.RoomID)
	}

	// Notify that join was successful
	client.WriteJSON(Message{
		Event:  "joined",
		RoomID: msg.RoomID,
		Role:   msg.Role,
	})

	// If both sender and receiver are present, notify them
	if room.sender != nil && room.receiver != nil {
		log.Printf("Room %s is ready (both peers connected)", msg.RoomID)
		room.sender.WriteJSON(Message{Event: "ready", Data: "Both peers connected"})
		room.receiver.WriteJSON(Message{Event: "ready", Data: "Both peers connected"})
	}
}

func handleOffer(client *Client, msg *Message) {
	room := getRoom(client.roomID)
	if room == nil {
		log.Println("Offer failed: room not found")
		return
	}

	room.mu.RLock()
	defer room.mu.RUnlock()

	if client.role != "sender" {
		log.Println("Offer failed: only sender can send offer")
		return
	}

	if room.receiver == nil {
		log.Println("Offer failed: no receiver in room")
		client.WriteJSON(Message{Event: "error", Data: "No receiver in room"})
		return
	}

	// Forward offer to receiver
	log.Printf("Forwarding offer from sender to receiver in room %s", client.roomID)
	room.receiver.WriteJSON(Message{
		Event: "offer",
		Data:  msg.Data,
	})
}

func handleAnswer(client *Client, msg *Message) {
	room := getRoom(client.roomID)
	if room == nil {
		log.Println("Answer failed: room not found")
		return
	}

	room.mu.RLock()
	defer room.mu.RUnlock()

	if client.role != "receiver" {
		log.Println("Answer failed: only receiver can send answer")
		return
	}

	if room.sender == nil {
		log.Println("Answer failed: no sender in room")
		client.WriteJSON(Message{Event: "error", Data: "No sender in room"})
		return
	}

	// Forward answer to sender
	log.Printf("Forwarding answer from receiver to sender in room %s", client.roomID)
	room.sender.WriteJSON(Message{
		Event: "answer",
		Data:  msg.Data,
	})
}

func handleCandidate(client *Client, msg *Message) {
	room := getRoom(client.roomID)
	if room == nil {
		log.Println("Candidate failed: room not found")
		return
	}

	room.mu.RLock()
	defer room.mu.RUnlock()

	// Forward ICE candidate to the other peer
	var target *Client
	if client.role == "sender" {
		target = room.receiver
	} else {
		target = room.sender
	}

	if target == nil {
		log.Println("Candidate failed: target peer not found")
		return
	}

	log.Printf("Forwarding ICE candidate from %s to %s in room %s", client.role, target.role, client.roomID)
	target.WriteJSON(Message{
		Event: "candidate",
		Data:  msg.Data,
	})
}

func getRoom(roomID string) *Room {
	roomsLock.RLock()
	defer roomsLock.RUnlock()
	return rooms[roomID]
}

func removeClientFromRoom(client *Client) {
	if client.roomID == "" {
		return
	}

	roomsLock.Lock()
	room, exists := rooms[client.roomID]
	if !exists {
		roomsLock.Unlock()
		return
	}
	roomsLock.Unlock()

	room.mu.Lock()
	defer room.mu.Unlock()

	if client.role == "sender" && room.sender == client {
		room.sender = nil
		log.Printf("Sender left room: %s", client.roomID)
		// Notify receiver that sender left
		if room.receiver != nil {
			room.receiver.WriteJSON(Message{Event: "peer-left", Data: "Sender disconnected"})
		}
	} else if client.role == "receiver" && room.receiver == client {
		room.receiver = nil
		log.Printf("Receiver left room: %s", client.roomID)
		// Notify sender that receiver left
		if room.sender != nil {
			room.sender.WriteJSON(Message{Event: "peer-left", Data: "Receiver disconnected"})
		}
	}

	// Clean up empty rooms
	if room.sender == nil && room.receiver == nil {
		roomsLock.Lock()
		delete(rooms, client.roomID)
		roomsLock.Unlock()
		log.Printf("Removed empty room: %s", client.roomID)
	}
}
