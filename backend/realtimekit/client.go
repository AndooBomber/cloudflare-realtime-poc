package realtimekit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://api.cloudflare.com/client/v4"

// Client is the RealtimeKit API client
type Client struct {
	accountID  string
	appID      string
	apiToken   string
	httpClient *http.Client
}

// NewClient creates a new RealtimeKit API client
func NewClient(accountID, appID, apiToken string) *Client {
	return &Client{
		accountID: accountID,
		appID:     appID,
		apiToken:  apiToken,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Meeting represents a RealtimeKit meeting
type Meeting struct {
	ID                string    `json:"id"`
	Title             string    `json:"title,omitempty"`
	Status            string    `json:"status,omitempty"`
	CreatedAt         time.Time `json:"created_at,omitempty"`
	UpdatedAt         time.Time `json:"updated_at,omitempty"`
	PreferredRegion   string    `json:"preferred_region,omitempty"`
	RecordOnStart     bool      `json:"record_on_start,omitempty"`
	LiveStreamOnStart bool      `json:"live_stream_on_start,omitempty"`
}

// Participant represents a meeting participant
type Participant struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	ClientInfo  map[string]interface{} `json:"client_specific_id,omitempty"`
	Permissions map[string]interface{} `json:"preset_name,omitempty"`
}

// ParticipantToken represents the auth token for a participant
type ParticipantToken struct {
	Token       string `json:"token"`
	AuthToken   string `json:"authToken,omitempty"`
	MeetingID   string `json:"meeting_id,omitempty"`
}

// APIResponse is the generic Cloudflare API response wrapper
type APIResponse[T any] struct {
	Success  bool     `json:"success"`
	Errors   []Error  `json:"errors,omitempty"`
	Messages []string `json:"messages,omitempty"`
	Result   T        `json:"result,omitempty"`
	Data     T        `json:"data,omitempty"`
}

// Error represents an API error
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *Client) buildURL(path string) string {
	return fmt.Sprintf("%s/accounts/%s/realtime/kit/%s%s", baseURL, c.accountID, c.appID, path)
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.buildURL(path), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// CreateMeeting creates a new meeting
func (c *Client) CreateMeeting(ctx context.Context, title string) (*Meeting, error) {
	body := map[string]interface{}{
		"title": title,
	}

	respBody, err := c.doRequest(ctx, http.MethodPost, "/meetings", body)
	if err != nil {
		return nil, err
	}

	var resp APIResponse[Meeting]
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Try Result first, then Data (Cloudflare API can use either)
	if resp.Result.ID != "" {
		return &resp.Result, nil
	}
	return &resp.Data, nil
}

// GetMeeting retrieves a meeting by ID
func (c *Client) GetMeeting(ctx context.Context, meetingID string) (*Meeting, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/meetings/"+meetingID, nil)
	if err != nil {
		return nil, err
	}

	var resp APIResponse[Meeting]
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if resp.Result.ID != "" {
		return &resp.Result, nil
	}
	return &resp.Data, nil
}

// ListMeetings lists all meetings
func (c *Client) ListMeetings(ctx context.Context) ([]Meeting, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/meetings", nil)
	if err != nil {
		return nil, err
	}

	var resp APIResponse[[]Meeting]
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(resp.Result) > 0 {
		return resp.Result, nil
	}
	return resp.Data, nil
}

// Preset represents a RealtimeKit preset configuration
type Preset struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName,omitempty"`
}

// ListPresets lists all available presets
func (c *Client) ListPresets(ctx context.Context) ([]Preset, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/presets", nil)
	if err != nil {
		return nil, err
	}

	var resp APIResponse[[]Preset]
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(resp.Result) > 0 {
		return resp.Result, nil
	}
	return resp.Data, nil
}

// AddParticipant adds a participant to a meeting and returns their auth token
func (c *Client) AddParticipant(ctx context.Context, meetingID, participantName string) (*ParticipantToken, error) {
	// Generate a unique participant ID
	participantID := fmt.Sprintf("participant-%d", time.Now().UnixNano())

	body := map[string]interface{}{
		"name":                participantName,
		"presetName":          "group_call_participant", // default preset
		"customParticipantId": participantID,
	}

	respBody, err := c.doRequest(ctx, http.MethodPost, "/meetings/"+meetingID+"/participants", body)
	if err != nil {
		return nil, err
	}

	var resp APIResponse[ParticipantToken]
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	token := &resp.Result
	if token.Token == "" {
		token = &resp.Data
	}
	token.MeetingID = meetingID

	return token, nil
}
