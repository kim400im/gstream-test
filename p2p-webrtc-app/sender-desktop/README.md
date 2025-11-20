# Sender Desktop

GStreamer를 사용하여 비디오/오디오를 생성하고 WebRTC를 통해 수신자에게 전송하는 데스크톱 애플리케이션입니다.

## 기능

- GStreamer 기반 미디어 생성
- WebRTC를 통한 P2P 미디어 전송
- VP8 비디오 코덱
- Opus 오디오 코덱
- WebSocket을 통한 자동 시그널링

## 사용법

```bash
# 기본 실행 (테스트 패턴 전송)
go run main.go

# Room ID 지정
go run main.go -room myroom

# 시그널링 서버 지정
go run main.go -server ws://192.168.1.100:8080/ws

# 웹캠 사용 (Windows)
go run main.go -video-src ksvideosrc

# 웹캠 사용 (Linux)
go run main.go -video-src "v4l2src device=/dev/video0"

# 웹캠 사용 (macOS)
go run main.go -video-src avfvideosrc
```

## 옵션

- `-server`: 시그널링 서버 WebSocket URL (기본값: `ws://localhost:8080/ws`)
- `-room`: Room ID (기본값: `default`)
- `-video-src`: GStreamer 비디오 소스 (기본값: `videotestsrc`)
- `-audio-src`: GStreamer 오디오 소스 (기본값: `audiotestsrc`)

## GStreamer 비디오 소스 예제

### 테스트 패턴
```bash
-video-src videotestsrc
```

### 웹캠 (플랫폼별)
```bash
# Windows
-video-src ksvideosrc

# Linux
-video-src "v4l2src device=/dev/video0"

# macOS
-video-src avfvideosrc
```

### 화면 캡처
```bash
# Linux (X11)
-video-src ximagesrc

# Windows
-video-src gdiscreencapsrc
```

### 파일 재생
```bash
-video-src "filesrc location=video.mp4 ! decodebin ! videoconvert"
```

## 빌드

```bash
go build -o sender
```

## 요구사항

- Go 1.21+
- GStreamer 1.0+
- GStreamer plugins: good, bad, ugly
