package api_client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) postJSON(path string, req any, out any, authToken string) error {
	b, _ := json.Marshal(req)
	r, err := http.NewRequest("POST", c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	r.Header.Set("Content-Type", "application/json")
	if authToken != "" {
		r.Header.Set("Authorization", "Bearer "+authToken)
	}
	resp, err := c.http.Do(r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("api %s: %s", path, string(body))
	}
	if out != nil {
		return json.Unmarshal(body, out)
	}
	return nil
}

func (c *Client) getJSON(path string, out any, authToken string) error {
	r, err := http.NewRequest("GET", c.baseURL+path, nil)
	if err != nil {
		return err
	}
	if authToken != "" {
		r.Header.Set("Authorization", "Bearer "+authToken)
	}
	resp, err := c.http.Do(r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("api %s: %s", path, string(body))
	}
	if out != nil {
		return json.Unmarshal(body, out)
	}
	return nil
}

type AuthResponse struct {
	User  any    `json:"user"`
	Token string `json:"token"`
}

type ActivityGroup struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Room struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

type Activity struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (c *Client) AuthTelegram(telegramID int64, name string) (string, error) {
	var out AuthResponse
	err := c.postJSON("/auth/telegram", map[string]any{"telegram_id": telegramID, "name": name}, &out, "")
	return out.Token, err
}

func (c *Client) ListActivityGroups(token string) ([]ActivityGroup, error) {
	var out []ActivityGroup
	err := c.getJSON("/activity-groups", &out, token)
	return out, err
}

func (c *Client) CreateActivityGroup(token string, title string) (ActivityGroup, error) {
	var out ActivityGroup
	err := c.postJSON("/activity-groups", map[string]any{"title": title}, &out, token)
	return out, err
}

func (c *Client) ListRooms(token string) ([]Room, error) {
	var out []Room
	err := c.getJSON("/rooms", &out, token)
	return out, err
}

func (c *Client) CreateActivity(token string, activityGroupID string, title string, roomIDs []string) (Activity, error) {
	var out Activity
	req := map[string]any{
		"activity_group_id": activityGroupID,
		"title":            title,
		"description":      "",
		"room_ids":         roomIDs,
	}
	err := c.postJSON("/activities", req, &out, token)
	return out, err
}
