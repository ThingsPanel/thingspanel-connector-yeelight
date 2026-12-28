package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

const connectorID = "yeelight"

type serviceClient struct{ endpoint string }

func newServiceClient(cfg map[string]any) (*serviceClient, error) {
	u, e := safeEndpoint(value(cfg, "base_url"), "yeelight")
	if e != nil {
		return nil, e
	}
	port := u.Port()
	if port == "" {
		port = "55443"
	}
	if port != "55443" {
		return nil, errors.New("Yeelight native port 55443 only")
	}
	return &serviceClient{net.JoinHostPort(u.Hostname(), port)}, nil
}
func (c *serviceClient) devices(ctx context.Context) ([]remoteDevice, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	conn, e := allowDial(ctx, "tcp", c.endpoint)
	if e != nil {
		return nil, errors.New("Yeelight connection failed")
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	_, e = io.WriteString(conn, "{\"id\":1,\"method\":\"get_prop\",\"params\":[\"power\",\"bright\",\"ct\",\"rgb\",\"name\"]}\r\n")
	if e != nil {
		return nil, errors.New("read request failed")
	}
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 1024), 16384)
	for i := 0; i < 16 && scanner.Scan(); i++ {
		var r struct {
			ID     int
			Result []string
			Error  json.RawMessage
			Method string
		}
		if json.Unmarshal(scanner.Bytes(), &r) != nil {
			return nil, errors.New("invalid Yeelight JSON")
		}
		if r.Method == "props" && r.ID == 0 {
			continue
		}
		if r.ID != 1 || len(r.Error) > 0 && string(r.Error) != "null" || len(r.Result) != 5 {
			return nil, errors.New("Yeelight response rejected")
		}
		p := r.Result
		if p[0] != "on" && p[0] != "off" {
			return nil, errors.New("invalid Yeelight power")
		}
		b, e := strconv.Atoi(p[1])
		if e != nil || b < 1 || b > 100 {
			return nil, errors.New("invalid brightness")
		}
		values := map[string]any{"on": p[0] == "on", "brightness_pct": b}
		if t, e := strconv.Atoi(p[2]); e == nil && t >= 1700 && t <= 6500 {
			values["color_temperature_k"] = t
		}
		if rgb, e := strconv.Atoi(p[3]); e == nil && rgb >= 0 && rgb <= 16777215 {
			values["rgb"] = rgb
		}
		name := strings.TrimSpace(p[4])
		if name == "" {
			name = "Yeelight"
		}
		return []remoteDevice{{fmt.Sprintf("endpoint:%s", c.endpoint), name, "light", values, time.Now()}}, nil
	}
	return nil, errors.New("no matching Yeelight response")
}
