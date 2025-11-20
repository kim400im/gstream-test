# Signaling Server

WebSocket-based signaling server for P2P WebRTC connections.

## Features

- Room-based peer matching
- SDP (Offer/Answer) exchange
- ICE candidate exchange
- No media relay (pure P2P signaling)
- Supports sender/receiver roles

## Installation

```bash
go mod download
```

## Usage

```bash
# Start the signaling server
go run main.go

# Or specify a different port
go run main.go -addr :9000
```

Default address: `localhost:8080`

## WebSocket Protocol

### Join a Room

```json
{
  "event": "join",
  "roomId": "room123",
  "role": "sender"
}
```

Role can be `"sender"` or `"receiver"`.

### Send Offer (Sender only)

```json
{
  "event": "offer",
  "data": "<SDP offer as JSON string>"
}
```

### Send Answer (Receiver only)

```json
{
  "event": "answer",
  "data": "<SDP answer as JSON string>"
}
```

### Send ICE Candidate

```json
{
  "event": "candidate",
  "data": "<ICE candidate as JSON string>"
}
```

## Events Received from Server

- `joined` - Successfully joined room
- `ready` - Both peers are connected
- `offer` - Received offer from sender
- `answer` - Received answer from receiver
- `candidate` - Received ICE candidate from peer
- `peer-left` - The other peer disconnected
- `error` - Error message
