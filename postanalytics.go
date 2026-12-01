package postanalytics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const Version = "0.1.0"

type Client struct { apiKey string; host string; http *http.Client }
type Event struct { Event string `json:"event"`; DistinctID string `json:"distinct_id"`; Properties map[string]any `json:"properties,omitempty"` }

func New(apiKey, host string, httpClient *http.Client) (*Client, error) {
	apiKey, host = strings.TrimSpace(apiKey), strings.TrimRight(strings.TrimSpace(host), "/")
	if apiKey == "" { return nil, fmt.Errorf("project API key is required") }
	if !strings.HasPrefix(host, "https://") && !strings.HasPrefix(host, "http://") { return nil, fmt.Errorf("host must be an absolute HTTP(S) URL") }
	if httpClient == nil { httpClient = &http.Client{Timeout: 10 * time.Second} }
	return &Client{apiKey: apiKey, host: host, http: httpClient}, nil
}

func (c *Client) Capture(ctx context.Context, event Event) error {
	if strings.TrimSpace(event.Event) == "" || event.DistinctID == "" { return fmt.Errorf("event name and distinct ID are required") }
	props := make(map[string]any, len(event.Properties)+2)
	for key, value := range event.Properties { props[key] = value }
	props["$lib"], props["$lib_version"] = "post-analytics-go", Version
	payload := map[string]any{"api_key": c.apiKey, "event": event.Event, "distinct_id": event.DistinctID, "properties": props, "timestamp": time.Now().UTC().Format(time.RFC3339Nano)}
	return c.post(ctx, "/i/v0/e/", payload, nil)
}

func (c *Client) Identify(ctx context.Context, userID, anonymousID string, properties map[string]any) error {
	if userID == "" { return fmt.Errorf("user ID is required") }
	props := map[string]any{"$set": properties}
	if anonymousID != "" { props["$anon_distinct_id"] = anonymousID }
	return c.Capture(ctx, Event{Event: "$identify", DistinctID: userID, Properties: props})
}

func (c *Client) LoadFeatureFlags(ctx context.Context, distinctID string, groups map[string]string) (map[string]any, error) {
	if distinctID == "" { return nil, fmt.Errorf("distinct ID is required") }
	payload := map[string]any{"api_key": c.apiKey, "distinct_id": distinctID}
	if len(groups) > 0 { payload["groups"] = groups }
	var result map[string]any
	err := c.post(ctx, "/flags/?v=2", payload, &result)
	return result, err
}

func (c *Client) post(ctx context.Context, path string, payload any, result any) error {
	body, err := json.Marshal(payload); if err != nil { return err }
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.host+path, bytes.NewReader(body)); if err != nil { return err }
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req); if err != nil { return err }; defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 { return fmt.Errorf("Post Analytics returned HTTP %d", resp.StatusCode) }
	if result != nil { return json.NewDecoder(resp.Body).Decode(result) }
	return nil
}
