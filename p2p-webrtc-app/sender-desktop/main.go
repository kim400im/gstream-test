// SPDX-FileCopyrightText: 2023 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//go:build !js
// +build !js

// sender-desktop sends video/audio to receiver via WebRTC using GStreamer
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strings"

	"github.com/go-gst/go-gst/gst"
	"github.com/go-gst/go-gst/gst/app"
	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

var (
	signalingServer = flag.String("server", "ws://localhost:8080/ws", "Signaling server WebSocket URL")
	roomID          = flag.String("room", "default", "Room ID to join")
	audioSrc        = flag.String("audio-src", "audiotestsrc", "GStreamer audio source")
	videoSrc        = flag.String("video-src", "videotestsrc", "GStreamer video source")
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

	log.Printf("Starting sender...")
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

	// Set connection state handler
	peerConnection.OnICEConnectionStateChange(func(connectionState webrtc.ICEConnectionState) {
		log.Printf("ICE Connection State changed: %s", connectionState.String())
	})

	// Create audio track
	audioTrack, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: "audio/opus"},
		"audio",
		"sender-audio",
	)
	if err != nil {
		log.Fatal("Failed to create audio track:", err)
	}

	_, err = peerConnection.AddTrack(audioTrack)
	if err != nil {
		log.Fatal("Failed to add audio track:", err)
	}

	// Create video track
	videoTrack, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: "video/vp8"},
		"video",
		"sender-video",
	)
	if err != nil {
		log.Fatal("Failed to create video track:", err)
	}

	_, err = peerConnection.AddTrack(videoTrack)
	if err != nil {
		log.Fatal("Failed to add video track:", err)
	}

	// Channel for signaling messages
	msgChan := make(chan Message, 10)
	go handleSignaling(conn, msgChan, peerConnection)

	// Join room as sender
	log.Printf("Joining room '%s' as sender...", *roomID)
	joinMsg := Message{
		Event:  "join",
		RoomID: *roomID,
		Role:   "sender",
	}
	if err := conn.WriteJSON(joinMsg); err != nil {
		log.Fatal("Failed to join room:", err)
	}

	// Wait for ready signal
	ready := false
	for !ready {
		msg := <-msgChan
		if msg.Event == "ready" {
			ready = true
			log.Println("Both peers connected, creating offer...")
		}
	}

	// Create offer
	offer, err := peerConnection.CreateOffer(nil)
	if err != nil {
		log.Fatal("Failed to create offer:", err)
	}

	// Set local description
	if err = peerConnection.SetLocalDescription(offer); err != nil {
		log.Fatal("Failed to set local description:", err)
	}

	// Wait for ICE gathering to complete
	gatherComplete := webrtc.GatheringCompletePromise(peerConnection)
	<-gatherComplete

	// Send offer to receiver via signaling server
	offerJSON, err := json.Marshal(peerConnection.LocalDescription())
	if err != nil {
		log.Fatal("Failed to marshal offer:", err)
	}

	log.Println("Sending offer to receiver...")
	offerMsg := Message{
		Event: "offer",
		Data:  string(offerJSON),
	}
	if err := conn.WriteJSON(offerMsg); err != nil {
		log.Fatal("Failed to send offer:", err)
	}

	// Wait for answer
	log.Println("Waiting for answer from receiver...")
	answerReceived := false
	for !answerReceived {
		msg := <-msgChan
		if msg.Event == "answer" {
			answerReceived = true
			var answer webrtc.SessionDescription
			if err := json.Unmarshal([]byte(msg.Data), &answer); err != nil {
				log.Fatal("Failed to unmarshal answer:", err)
			}
			if err := peerConnection.SetRemoteDescription(answer); err != nil {
				log.Fatal("Failed to set remote description:", err)
			}
			log.Println("Answer received and set")
		}
	}

	// Start streaming media
	log.Println("Starting media streaming...")
	go pipelineForCodec("opus", []*webrtc.TrackLocalStaticSample{audioTrack}, *audioSrc)
	go pipelineForCodec("vp8", []*webrtc.TrackLocalStaticSample{videoTrack}, *videoSrc)

	log.Println("Sender is running. Press Ctrl+C to stop.")

	// Wait for interrupt signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	<-interrupt

	log.Println("Shutting down sender...")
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

		// Handle ICE candidates from receiver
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

func pipelineForCodec(codecName string, tracks []*webrtc.TrackLocalStaticSample, pipelineSrc string) {
	pipelineStr := "appsink name=appsink"

	switch codecName {
	case "vp8":
		pipelineStr = pipelineSrc + " ! vp8enc error-resilient=partitions keyframe-max-dist=10 auto-alt-ref=true cpu-used=5 deadline=1 ! " + pipelineStr
	case "vp9":
		pipelineStr = pipelineSrc + " ! vp9enc ! " + pipelineStr
	case "h264":
		pipelineStr = pipelineSrc + " ! video/x-raw,format=I420 ! x264enc speed-preset=ultrafast tune=zerolatency key-int-max=20 ! video/x-h264,stream-format=byte-stream ! " + pipelineStr
	case "opus":
		pipelineStr = pipelineSrc + " ! opusenc ! " + pipelineStr
	case "pcmu":
		pipelineStr = pipelineSrc + " ! audio/x-raw, rate=8000 ! mulawenc ! " + pipelineStr
	case "pcma":
		pipelineStr = pipelineSrc + " ! audio/x-raw, rate=8000 ! alawenc ! " + pipelineStr
	default:
		panic("Unhandled codec " + codecName)
	}

	pipeline, err := gst.NewPipelineFromString(pipelineStr)
	if err != nil {
		panic(err)
	}

	if err = pipeline.SetState(gst.StatePlaying); err != nil {
		panic(err)
	}

	appSink, err := pipeline.GetElementByName("appsink")
	if err != nil {
		panic(err)
	}

	app.SinkFromElement(appSink).SetCallbacks(&app.SinkCallbacks{
		NewSampleFunc: func(sink *app.Sink) gst.FlowReturn {
			sample := sink.PullSample()
			if sample == nil {
				return gst.FlowEOS
			}

			buffer := sample.GetBuffer()
			if buffer == nil {
				return gst.FlowError
			}

			samples := buffer.Map(gst.MapRead).Bytes()
			defer buffer.Unmap()

			for _, t := range tracks {
				if err := t.WriteSample(media.Sample{
					Data:     samples,
					Duration: *buffer.Duration().AsDuration(),
				}); err != nil {
					log.Printf("Failed to write sample: %v", err)
				}
			}

			return gst.FlowOK
		},
	})

	log.Printf("Started %s pipeline: %s", strings.ToUpper(codecName), pipelineStr)
}
