FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /agent ./cmd/agent

FROM alpine:3.21
RUN addgroup -S agent && adduser -S -G agent agent
USER agent
COPY --from=build /agent /agent
EXPOSE 8083
ENTRYPOINT ["/agent"]
