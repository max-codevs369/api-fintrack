FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/fintrack-api .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && adduser -D -H app
USER app
COPY --from=build /out/fintrack-api /usr/local/bin/fintrack-api
ENV GIN_MODE=release TZ=Asia/Jakarta PORT=8080
EXPOSE 8080
CMD ["fintrack-api"]
