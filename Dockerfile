FROM golang:1.23-alpine AS build

WORKDIR /src

COPY go.mod ./
COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o /out/gomem .

FROM alpine:3.22

RUN apk add --no-cache curl \
	&& adduser -D -H -u 10001 appuser

COPY --from=build /out/gomem /gomem

ENV PORT=8080

EXPOSE 8080

USER appuser

ENTRYPOINT ["/gomem"]