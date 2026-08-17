package agent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"nhooyr.io/websocket"
)

type message struct {
	Type    string              `json:"type"`
	ID      string              `json:"id,omitempty"`
	Method  string              `json:"method,omitempty"`
	Path    string              `json:"path,omitempty"`
	Headers map[string][]string `json:"headers,omitempty"`
	Status  int                 `json:"status,omitempty"`
	Body    string              `json:"body,omitempty"`
	Error   string              `json:"error,omitempty"`
}

func Run(ctx context.Context, cfg Config, logger *slog.Logger) error {
	backoff := time.Second
	for ctx.Err() == nil {
		err := runOnce(ctx, cfg, logger)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		logger.Warn("connection lost", "error", err, "retry_in", backoff)
		jitter := time.Duration(rand.IntN(500)) * time.Millisecond
		select {
		case <-time.After(backoff + jitter):
		case <-ctx.Done():
			return ctx.Err()
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
	return ctx.Err()
}
func runOnce(ctx context.Context, cfg Config, logger *slog.Logger) error {
	endpoint, err := url.Parse(strings.TrimRight(cfg.Gateway, "/") + "/v1/tunnels/connect")
	if err != nil {
		return err
	}
	if endpoint.Scheme == "https" {
		endpoint.Scheme = "wss"
	} else {
		endpoint.Scheme = "ws"
	}
	query := endpoint.Query()
	query.Set("token", cfg.ClientToken)
	endpoint.RawQuery = query.Encode()
	conn, _, err := websocket.Dial(ctx, endpoint.String(), nil)
	if err != nil {
		return err
	}
	defer conn.Close(websocket.StatusNormalClosure, "shutdown")
	logger.Info("tunnel connected", "name", cfg.Name, "services", len(cfg.Services))
	var writes sync.Mutex
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		var request message
		if json.Unmarshal(data, &request) != nil || request.Type != "request" {
			continue
		}
		go handle(ctx, conn, &writes, cfg, request, logger)
	}
}
func handle(ctx context.Context, conn *websocket.Conn, writes *sync.Mutex, cfg Config, request message, logger *slog.Logger) {
	response := message{Type: "response", ID: request.ID, Status: 502}
	serviceName := "default"
	if values := request.Headers["X-Neon-Service"]; len(values) > 0 && values[0] != "" {
		serviceName = values[0]
	}
	origin, ok := cfg.Services[serviceName]
	if !ok && len(cfg.Services) == 1 {
		for _, value := range cfg.Services {
			origin = value
			ok = true
		}
	}
	if !ok {
		response.Error = "unknown service"
		writeMessage(ctx, conn, writes, response)
		return
	}
	target, err := url.Parse(origin)
	if err != nil {
		response.Error = "invalid local origin"
		writeMessage(ctx, conn, writes, response)
		return
	}
	relative, err := url.Parse(request.Path)
	if err != nil {
		response.Error = "invalid request path"
		writeMessage(ctx, conn, writes, response)
		return
	}
	target = target.ResolveReference(relative)
	body, err := base64.StdEncoding.DecodeString(request.Body)
	if err != nil {
		response.Error = "invalid body"
		writeMessage(ctx, conn, writes, response)
		return
	}
	req, err := http.NewRequestWithContext(ctx, request.Method, target.String(), bytes.NewReader(body))
	if err != nil {
		response.Error = "invalid request"
		writeMessage(ctx, conn, writes, response)
		return
	}
	req.Header = filteredHeaders(http.Header(request.Headers))
	req.Header.Del("X-Neon-Service")
	client := http.Client{Timeout: 60 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	result, err := client.Do(req)
	if err != nil {
		response.Error = "local service unavailable"
		writeMessage(ctx, conn, writes, response)
		return
	}
	defer result.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(result.Body, 32<<20))
	if err != nil {
		response.Error = "local response failed"
		writeMessage(ctx, conn, writes, response)
		return
	}
	response.Status = result.StatusCode
	response.Headers = filteredHeaders(result.Header)
	response.Body = base64.StdEncoding.EncodeToString(payload)
	writeMessage(ctx, conn, writes, response)
	logger.Info("request proxied", "service", serviceName, "method", request.Method, "status", response.Status)
}
func writeMessage(ctx context.Context, conn *websocket.Conn, writes *sync.Mutex, value message) {
	raw, _ := json.Marshal(value)
	writes.Lock()
	defer writes.Unlock()
	_ = conn.Write(ctx, websocket.MessageText, raw)
}
func filteredHeaders(source http.Header) http.Header {
	blocked := map[string]bool{"connection": true, "proxy-connection": true, "keep-alive": true, "transfer-encoding": true, "upgrade": true}
	out := http.Header{}
	for key, values := range source {
		if !blocked[strings.ToLower(key)] {
			for _, value := range values {
				out.Add(key, value)
			}
		}
	}
	return out
}

var _ = errors.New
