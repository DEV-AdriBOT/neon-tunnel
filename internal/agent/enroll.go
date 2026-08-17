package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func Enroll(ctx context.Context, gateway, token, path string, services map[string]string) error {
	body, _ := json.Marshal(map[string]string{"token": token})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(gateway, "/")+"/v1/tunnels/enroll", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 20 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return fmt.Errorf("gateway rejected enrollment: %s", response.Status)
	}
	var result struct{ ID, Name, ClientToken, Gateway string }
	if err = json.NewDecoder(response.Body).Decode(&result); err != nil {
		return err
	}
	return saveConfig(path, Config{ID: result.ID, Name: result.Name, Gateway: result.Gateway, ClientToken: result.ClientToken, Services: services})
}
