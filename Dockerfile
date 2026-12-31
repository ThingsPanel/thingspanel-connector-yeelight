FROM golang:1.23.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/app .
FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 app
COPY --from=build /out/app /app
COPY LICENSE NOTICE /licenses/
COPY licenses/ /licenses/dependencies/
USER 65534:65534
EXPOSE 9001
ENTRYPOINT ["/app"]
