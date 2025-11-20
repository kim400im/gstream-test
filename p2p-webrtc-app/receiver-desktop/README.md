# Receiver Desktop

WebRTC를 통해 미디어를 수신하고 GStreamer로 재생하는 데스크톱 애플리케이션입니다.

## 기능

- WebRTC를 통한 P2P 미디어 수신
- GStreamer 기반 미디어 재생
- 자동 비디오/오디오 윈도우 표시
- VP8/VP9/H264 비디오 코덱 지원
- Opus/G722 오디오 코덱 지원
- WebSocket을 통한 자동 시그널링

## 사용법

```bash
# 기본 실행
go run main.go

# Room ID 지정
go run main.go -room myroom

# 시그널링 서버 지정
go run main.go -server ws://192.168.1.100:8080/ws
```

## 옵션

- `-server`: 시그널링 서버 WebSocket URL (기본값: `ws://localhost:8080/ws`)
- `-room`: Room ID (기본값: `default`)

## 동작 방식

1. 시그널링 서버에 연결
2. 지정된 Room에 수신자로 참가
3. 송신자의 Offer 대기
4. Answer 생성 및 전송
5. WebRTC P2P 연결 수립
6. 미디어 트랙 수신 시 자동으로 비디오/오디오 윈도우 표시

## 지원 코덱

### 비디오
- VP8
- VP9
- H264

### 오디오
- Opus
- G722

## 빌드

```bash
go build -o receiver
```

## 요구사항

- Go 1.21+
- GStreamer 1.0+
- GStreamer plugins: good, bad, ugly
- 비디오/오디오 출력 장치

## 문제 해결

### 비디오 윈도우가 안 뜨는 경우
- GStreamer autovideosink가 제대로 설치되었는지 확인
- 로그에서 "Track started" 메시지 확인

### 오디오가 안 들리는 경우
- GStreamer autoaudiosink가 제대로 설치되었는지 확인
- 시스템 오디오 설정 확인
