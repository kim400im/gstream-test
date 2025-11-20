# 빠른 시작 가이드

## 3단계로 시작하기

### 사전 준비
GStreamer가 설치되어 있어야 합니다. Windows MSYS2에서:
```bash
pacman -S mingw-w64-x86_64-gstreamer mingw-w64-x86_64-gst-plugins-good mingw-w64-x86_64-gst-plugins-bad
```

### 1단계: 시그널링 서버 실행

새 터미널을 열고:
```bash
cd signaling-server
go run main.go
```

출력:
```
2025/11/20 14:17:00 Signaling server starting on :8080
```

### 2단계: 수신자 실행

새 터미널을 열고:
```bash
cd receiver-desktop
go run main.go -room test
```

출력:
```
2025/11/20 14:17:15 Starting receiver...
2025/11/20 14:17:15 Connecting to signaling server: ws://localhost:8080/ws
2025/11/20 14:17:15 Connected to signaling server
2025/11/20 14:17:15 Joining room 'test' as receiver...
2025/11/20 14:17:15 Waiting for offer from sender...
```

### 3단계: 송신자 실행

또 다른 터미널을 열고:
```bash
cd sender-desktop
go run main.go -room test
```

출력:
```
2025/11/20 14:17:30 Starting sender...
2025/11/20 14:17:30 Connecting to signaling server: ws://localhost:8080/ws
2025/11/20 14:17:30 Connected to signaling server
2025/11/20 14:17:30 Joining room 'test' as sender...
2025/11/20 14:17:30 Both peers connected, creating offer...
2025/11/20 14:17:30 Sending offer to receiver...
2025/11/20 14:17:31 Answer received and set
2025/11/20 14:17:31 Starting media streaming...
2025/11/20 14:17:31 Started VP8 pipeline...
2025/11/20 14:17:31 Started OPUS pipeline...
2025/11/20 14:17:31 Sender is running. Press Ctrl+C to stop.
```

### 결과

몇 초 후 수신자 측에서 **비디오 윈도우**가 자동으로 나타나며, 송신자가 보내는 테스트 패턴(색상 바)이 표시됩니다.

## 웹캠 사용하기

### Windows
```bash
cd sender-desktop
go run main.go -room test -video-src ksvideosrc
```

### Linux
```bash
cd sender-desktop
go run main.go -room test -video-src "v4l2src device=/dev/video0"
```

### macOS
```bash
cd sender-desktop
go run main.go -room test -video-src avfvideosrc
```

## 다른 컴퓨터에서 연결하기

### 1. 시그널링 서버를 공개 IP에서 실행
```bash
cd signaling-server
go run main.go -addr :8080
```

### 2. 송신자 (컴퓨터 A)
```bash
cd sender-desktop
go run main.go -server ws://192.168.1.100:8080/ws -room myroom
```

### 3. 수신자 (컴퓨터 B)
```bash
cd receiver-desktop
go run main.go -server ws://192.168.1.100:8080/ws -room myroom
```

(192.168.1.100은 시그널링 서버가 실행 중인 컴퓨터의 IP 주소)

## 문제 해결

### "Failed to connect to signaling server"
→ 시그널링 서버가 실행 중인지 확인하세요.

### 비디오 창이 안 뜨는 경우
→ 로그에서 "Track started" 메시지를 확인하고, GStreamer가 제대로 설치되었는지 확인하세요.

### "Room already has a sender/receiver"
→ 같은 Room에는 송신자 1명, 수신자 1명만 참여할 수 있습니다. 다른 Room ID를 사용하세요.

## 정지하기

각 프로그램에서 `Ctrl+C`를 눌러 종료합니다.
