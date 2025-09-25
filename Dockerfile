# 빌드 스테이지
FROM golang:1.22.0-alpine AS builder

WORKDIR /app

# 빌드에 필요한 의존성 설치
RUN apk add --no-cache gcc musl-dev

# Go 모듈 파일들 먼저 복사
COPY go.mod go.sum ./
RUN go mod download

# 소스 코드 복사
COPY . .

# 빌드
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-w -s" -o reserve ./main.go

# 최종 스테이지
FROM alpine:latest

WORKDIR /app

# 타임존 설정을 위한 패키지 설치 (필요한 경우)
RUN apk add --no-cache tzdata

ENV ENV_VAR=prod

# 빌드된 바이너리만 복사
COPY --from=builder /app/reserve .
COPY --from=builder /app/env ./env

# 업로드 디렉토리 생성
RUN mkdir -p /app/uploads
# 권한 설정
RUN chmod 777 /app/uploads

CMD ["./reserve"]

# docker buildx build --platform=linux/amd64 -f Dockerfile -t reserve:back-v0.0.3 .
# docker buildx build --push --platform=linux/amd64 -f Dockerfile -t a81110/reserve:back-v0.0.1 .
# docker run -d -p 7199:7199 a81110/reserve:back-v0.0.1
# sudo docker run -d -p 7199:7199 --name reserve-back -v /home/ubuntu/uploads:/app/uploads a81110/reserve:back-v