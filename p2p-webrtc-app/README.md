# P2P WebRTC Desktop Application

P2P (Peer-to-Peer) WebRTC 기반 데스크톱 애플리케이션으로, GStreamer를 사용하여 미디어를 송수신합니다.

## 구조

```
[Sender Desktop]  ←WebSocket→  [Signaling Server]  ←WebSocket→  [Receiver Desktop]
    (Go App)                    (SDP 교환만)                      (Go App)
       │                                                               │
       └──────────────────────── WebRTC P2P ─────────────────────────┘
                              (미디어 직접 전송)
```

### 특징

- ✅ **P2P 직접 연결**: 미디어는 시그널링 서버를 거치지 않고 송신자와 수신자 간 직접 전송
- ✅ **자동 시그널링**: WebSocket을 통한 자동 SDP/ICE 교환
- ✅ **Room 기반**: Room ID로 송신자와 수신자 매칭
- ✅ **GStreamer 기반**: 강력한 미디어 처리 파이프라인
- ✅ **데스크톱 앱**: 명령줄 도구로 간편하게 실행

## 구성 요소

### 1. Signaling Server
WebSocket 기반 시그널링 서버로 SDP/ICE 교환만 중계합니다.

### 2. Sender Desktop
GStreamer를 사용하여 비디오/오디오를 생성하고 WebRTC로 전송합니다.

### 3. Receiver Desktop
WebRTC로 미디어를 수신하고 GStreamer로 재생합니다.

## 사전 요구사항

### GStreamer 설치

#### Windows (MSYS2/MinGW64)
```bash
pacman -S mingw-w64-x86_64-gstreamer \
          mingw-w64-x86_64-gst-libav \
          mingw-w64-x86_64-gst-plugins-good \
          mingw-w64-x86_64-gst-plugins-bad \
          mingw-w64-x86_64-gst-plugins-ugly
```

#### Linux (Debian/Ubuntu)
```bash
sudo apt-get install libgstreamer1.0-dev \
                     libgstreamer-plugins-base1.0-dev \
                     gstreamer1.0-plugins-good \
                     gstreamer1.0-plugins-bad
```

#### macOS
```bash
brew install gst-plugins-good pkg-config
export PKG_CONFIG_PATH="/usr/local/opt/libffi/lib/pkgconfig"
```

### Go 설치
Go 1.21 이상이 필요합니다.

## 설치

각 디렉토리에서 의존성 설치:

```bash
# Signaling Server
cd signaling-server
go mod download

# Sender Desktop
cd ../sender-desktop
go mod download

# Receiver Desktop
cd ../receiver-desktop
go mod download
```

## 사용 방법

### 1단계: 시그널링 서버 시작

```bash
cd signaling-server
go run main.go
```

기본 주소: `localhost:8080`

다른 포트 사용:
```bash
go run main.go -addr :9000
```

### 2단계: 수신자 시작

새 터미널에서:

```bash
cd receiver-desktop
go run main.go -room myroom
```

옵션:
- `-server`: 시그널링 서버 주소 (기본값: `ws://localhost:8080/ws`)
- `-room`: Room ID (기본값: `default`)

### 3단계: 송신자 시작

또 다른 터미널에서:

```bash
cd sender-desktop
go run main.go -room myroom
```

옵션:
- `-server`: 시그널링 서버 주소 (기본값: `ws://localhost:8080/ws`)
- `-room`: Room ID (기본값: `default`)
- `-video-src`: GStreamer 비디오 소스 (기본값: `videotestsrc`)
- `-audio-src`: GStreamer 오디오 소스 (기본값: `audiotestsrc`)

### 커스텀 비디오 소스 예제

#### 웹캠 사용 (Linux)
```bash
go run main.go -room myroom -video-src "v4l2src device=/dev/video0"
```

#### 웹캠 사용 (Windows)
```bash
go run main.go -room myroom -video-src "ksvideosrc"
```

#### 웹캠 사용 (macOS)
```bash
go run main.go -room myroom -video-src "avfvideosrc"
```

#### 화면 캡처 (Linux)
```bash
go run main.go -room myroom -video-src "ximagesrc"
```

## 빌드

각 컴포넌트를 독립 실행 파일로 빌드:

```bash
# Signaling Server
cd signaling-server
go build -o signaling-server

# Sender
cd ../sender-desktop
go build -o sender

# Receiver
cd ../receiver-desktop
go build -o receiver
```

## 네트워크 구성

### 로컬 네트워크
같은 네트워크에 있다면 추가 설정 없이 작동합니다.

### 인터넷을 통한 연결
NAT 뒤에 있는 경우 TURN 서버가 필요할 수 있습니다. 

코드에서 TURN 서버 추가 (sender-desktop/main.go 및 receiver-desktop/main.go):

```go
config := webrtc.Configuration{
    ICEServers: []webrtc.ICEServer{
        {
            URLs: []string{"stun:stun.l.google.com:19302"},
        },
        {
            URLs:       []string{"turn:your-turn-server.com:3478"},
            Username:   "username",
            Credential: "password",
        },
    },
}
```

## 문제 해결

### GStreamer 관련 에러
- GStreamer가 제대로 설치되었는지 확인: `gst-inspect-1.0 --version`
- 필요한 플러그인 확인: `gst-inspect-1.0 vp8enc`

### 연결 실패
- 방화벽 설정 확인
- 같은 Room ID 사용 확인
- 시그널링 서버가 실행 중인지 확인

### 비디오/오디오 없음
- 로그에서 "Track started" 메시지 확인
- ICE 연결 상태 확인 (로그에서 "ICE Connection State")

## 아키텍처

### 시그널링 프로토콜

1. **Join**: 클라이언트가 Room에 참가
2. **Ready**: 송신자와 수신자 모두 연결됨
3. **Offer**: 송신자가 SDP offer 생성 및 전송
4. **Answer**: 수신자가 SDP answer 생성 및 전송
5. **ICE Candidates**: 양방향으로 ICE candidate 교환
6. **WebRTC 연결**: P2P 미디어 스트림 시작

### 미디어 파이프라인

**Sender:**
```
GStreamer Source → Encoder (VP8/Opus) → WebRTC Track → Network
```

**Receiver:**
```
Network → WebRTC Track → RTP Depayloader → Decoder → GStreamer Sink
```

## 라이선스

MIT License (Pion 커뮤니티)

## 참고

이 프로젝트는 다음 Pion 예제를 기반으로 합니다:
- `gstreamer-send`
- `gstreamer-receive`
- `sfu-ws`
