# 한 대 컴퓨터로 테스트하기

## 방법 1: 3개의 터미널 수동 실행

### 터미널 1: 시그널링 서버
```bash
cd C:\Users\min20\coding\example-webrtc-applications\p2p-webrtc-app\signaling-server
go run main.go
```

### 터미널 2: 수신자
```bash
cd C:\Users\min20\coding\example-webrtc-applications\p2p-webrtc-app\receiver-desktop
go run main.go -room test
```

### 터미널 3: 송신자
```bash
cd C:\Users\min20\coding\example-webrtc-applications\p2p-webrtc-app\sender-desktop
go run main.go -room test
```

## 방법 2: 빌드 후 실행

먼저 빌드:
```bash
cd C:\Users\min20\coding\example-webrtc-applications\p2p-webrtc-app

# 시그널링 서버 빌드
cd signaling-server
go build -o signaling-server.exe

# 송신자 빌드
cd ..\sender-desktop
go build -o sender.exe

# 수신자 빌드
cd ..\receiver-desktop
go build -o receiver.exe
```

그런 다음 각 터미널에서:

**터미널 1:**
```bash
cd C:\Users\min20\coding\example-webrtc-applications\p2p-webrtc-app\signaling-server
.\signaling-server.exe
```

**터미널 2:**
```bash
cd C:\Users\min20\coding\example-webrtc-applications\p2p-webrtc-app\receiver-desktop
.\receiver.exe -room test
```

**터미널 3:**
```bash
cd C:\Users\min20\coding\example-webrtc-applications\p2p-webrtc-app\sender-desktop
.\sender.exe -room test
```

## 예상 결과

1. **시그널링 서버**: "Signaling server starting on :8080" 출력
2. **수신자**: "Waiting for offer from sender..." 출력
3. **송신자** 시작 후: 
   - "Starting media streaming..." 출력
   - 수신자에 비디오 윈도우가 자동으로 나타남
   - 컬러 바 테스트 패턴이 보임

## 실행 순서

1️⃣ 시그널링 서버 먼저 시작
2️⃣ 수신자 시작 (송신자 대기 중)
3️⃣ 송신자 시작 → 즉시 연결!

## 정지

각 프로그램에서 `Ctrl+C` 누르기
