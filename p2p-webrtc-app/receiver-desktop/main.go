// SPDX-FileCopyrightText: 2023 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//go:build !js
// +build !js

// receiver-desktop receives video/audio via WebRTC and plays using GStreamer
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/go-gst/go-gst/gst"
	"github.com/go-gst/go-gst/gst/app"
	"github.com/gorilla/websocket"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
)

var (
	signalingServer = flag.String("server", "ws://localhost:8080/ws", "Signaling server WebSocket URL")
	roomID          = flag.String("room", "default", "Room ID to join")
)

type Message struct {
	Event  string `json:"event"`
	Data   string `json:"data"`
	RoomID string `json:"roomId,omitempty"`
	Role   string `json:"role,omitempty"`
}

func main() {
	flag.Parse()

	// Initialize GStreamer
	gst.Init(nil)

	log.Printf("Starting receiver...")
	log.Printf("Signaling Server: %s", *signalingServer)
	log.Printf("Room ID: %s", *roomID)

	// Connect to signaling server
	u, err := url.Parse(*signalingServer)
	if err != nil {
		log.Fatal("Invalid server URL:", err)
	}

	log.Printf("Connecting to signaling server: %s", u.String())
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("Failed to connect to signaling server:", err)
	}
	defer conn.Close()

	log.Println("Connected to signaling server")

	// Prepare WebRTC configuration
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	// Create a new RTCPeerConnection
	peerConnection, err := webrtc.NewPeerConnection(config)
	if err != nil {
		log.Fatal("Failed to create peer connection:", err)
	}
	defer peerConnection.Close()

	// Set up track handler
	peerConnection.OnTrack(func(track *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		codecName := strings.Split(track.Codec().RTPCodecCapability.MimeType, "/")[1]
		log.Printf("Track started: Type=%s, Codec=%s, ID=%s", track.Kind(), codecName, track.ID())

		// Send PLI for video tracks
		if track.Kind() == webrtc.RTPCodecTypeVideo {
			go func() {
				ticker := time.NewTicker(time.Second * 3)
				defer ticker.Stop()
				for range ticker.C {
					if err := peerConnection.WriteRTCP([]rtcp.Packet{
						&rtcp.PictureLossIndication{MediaSSRC: uint32(track.SSRC())},
					}); err != nil {
						log.Printf("Failed to send PLI: %v", err)
						return
					}
				}
			}()
		}

		// Create GStreamer pipeline for this track
		appSrc := pipelineForCodec(track, codecName)

		// Read RTP packets and push to GStreamer
		buf := make([]byte, 1400)
		for {
			i, _, readErr := track.Read(buf)
			if readErr != nil {
				log.Printf("Track read error: %v", readErr)
				return
			}

			appSrc.PushBuffer(gst.NewBufferFromBytes(buf[:i]))
		}
	})

	// Set connection state handler
	peerConnection.OnICEConnectionStateChange(func(connectionState webrtc.ICEConnectionState) {
		log.Printf("ICE Connection State changed: %s", connectionState.String())
	})

	// Channel for signaling messages
	msgChan := make(chan Message, 10)
	go handleSignaling(conn, msgChan, peerConnection)

	// Join room as receiver
	log.Printf("Joining room '%s' as receiver...", *roomID)
	joinMsg := Message{
		Event:  "join",
		RoomID: *roomID,
		Role:   "receiver",
	}
	if err := conn.WriteJSON(joinMsg); err != nil {
		log.Fatal("Failed to join room:", err)
	}

	// Wait for offer from sender
	log.Println("Waiting for offer from sender...")
	offerReceived := false
	for !offerReceived {
		msg := <-msgChan
		if msg.Event == "offer" {
			offerReceived = true
			log.Println("Received offer from sender")

			var offer webrtc.SessionDescription
			if err := json.Unmarshal([]byte(msg.Data), &offer); err != nil {
				log.Fatal("Failed to unmarshal offer:", err)
			}

			// Set remote description
			if err := peerConnection.SetRemoteDescription(offer); err != nil {
				log.Fatal("Failed to set remote description:", err)
			}

			// Create answer
			answer, err := peerConnection.CreateAnswer(nil)
			if err != nil {
				log.Fatal("Failed to create answer:", err)
			}

			// Set local description
			if err := peerConnection.SetLocalDescription(answer); err != nil {
				log.Fatal("Failed to set local description:", err)
			}

			// Wait for ICE gathering to complete
			gatherComplete := webrtc.GatheringCompletePromise(peerConnection)
			<-gatherComplete

			// Send answer to sender via signaling server
			answerJSON, err := json.Marshal(peerConnection.LocalDescription())
			if err != nil {
				log.Fatal("Failed to marshal answer:", err)
			}

			log.Println("Sending answer to sender...")
			answerMsg := Message{
				Event: "answer",
				Data:  string(answerJSON),
			}
			if err := conn.WriteJSON(answerMsg); err != nil {
				log.Fatal("Failed to send answer:", err)
			}

			log.Println("Answer sent, waiting for media...")
		}
	}

	log.Println("Receiver is running. Press Ctrl+C to stop.")

	// Wait for interrupt signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	<-interrupt

	log.Println("Shutting down receiver...")
}

func handleSignaling(conn *websocket.Conn, msgChan chan Message, pc *webrtc.PeerConnection) {
	// Handle ICE candidates
	pc.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate == nil {
			return
		}

		candidateJSON, err := json.Marshal(candidate.ToJSON())
		if err != nil {
			log.Printf("Failed to marshal ICE candidate: %v", err)
			return
		}

		msg := Message{
			Event: "candidate",
			Data:  string(candidateJSON),
		}

		if err := conn.WriteJSON(msg); err != nil {
			log.Printf("Failed to send ICE candidate: %v", err)
		}
	})

	// Read messages from signaling server
	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			return
		}

		log.Printf("Received signaling message: %s", msg.Event)

		// Handle ICE candidates from sender
		if msg.Event == "candidate" {
			var candidate webrtc.ICECandidateInit
			if err := json.Unmarshal([]byte(msg.Data), &candidate); err != nil {
				log.Printf("Failed to unmarshal ICE candidate: %v", err)
				continue
			}
			if err := pc.AddICECandidate(candidate); err != nil {
				log.Printf("Failed to add ICE candidate: %v", err)
			}
			continue
		}

		// Forward other messages to main goroutine
		msgChan <- msg
	}
}

func pipelineForCodec(track *webrtc.TrackRemote, codecName string) *app.Source {
	pipelineString := "appsrc format=time is-live=true do-timestamp=true name=src ! application/x-rtp"

	switch strings.ToLower(codecName) {
	case "vp8":
		pipelineString += fmt.Sprintf(", payload=%d, encoding-name=VP8-DRAFT-IETF-01 ! rtpvp8depay ! decodebin ! autovideosink", track.PayloadType())
	case "opus":
		pipelineString += fmt.Sprintf(", payload=%d, encoding-name=OPUS ! rtpopusdepay ! decodebin ! autoaudiosink", track.PayloadType())
	case "vp9":
		pipelineString += " ! rtpvp9depay ! decodebin ! autovideosink"
	case "h264":
		pipelineString += " ! rtph264depay ! decodebin ! autovideosink"
	case "g722":
		pipelineString += " clock-rate=8000 ! rtpg722depay ! decodebin ! autoaudiosink"
	default:
		log.Printf("Warning: Unhandled codec %s, using default pipeline", codecName)
		pipelineString += " ! decodebin ! autovideosink"
	}

	log.Printf("Creating pipeline: %s", pipelineString)

	pipeline, err := gst.NewPipelineFromString(pipelineString)
	if err != nil {
		panic(fmt.Sprintf("Failed to create pipeline: %v", err))
	}

	if err = pipeline.SetState(gst.StatePlaying); err != nil {
		panic(fmt.Sprintf("Failed to set pipeline to playing: %v", err))
	}

	appSrc, err := pipeline.GetElementByName("src")
	if err != nil {
		panic(fmt.Sprintf("Failed to get appsrc element: %v", err))
	}

	return app.SrcFromElement(appSrc)
}
