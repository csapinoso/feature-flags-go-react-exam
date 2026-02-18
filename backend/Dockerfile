# Backend Dockerfile — build and run the Go API
# TODO: Ensure server listens on PORT (default 8080) and EXPOSE 8080
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
EXPOSE 8080
ENV PORT=8080
COPY --from=build /app/server /server
CMD ["/server"]
