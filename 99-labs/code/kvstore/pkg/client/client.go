package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"kvstore/pkg/api"
)

// ErrVersionConflict indicates that an update must use a newer version.
var ErrVersionConflict = errors.New("key-value store version conflict")

type client struct {
	url  string
	http *http.Client
}

// NewClient creates a client for a key-value store at addr.
func NewClient(addr string) Client {
	if strings.HasPrefix(addr, ":") {
		addr = "localhost" + addr
	}
	return &client{
		url:  "http://" + addr,
		http: &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *client) Get(key string) (api.VersionedValue, error) {
	var value api.VersionedValue
	query := url.Values{"id": {key}}
	err := c.request(http.MethodGet, "/api/get?"+query.Encode(), nil, &value)
	return value, err
}

func (c *client) Put(value api.VersionedKeyValue) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.request(http.MethodPost, "/api/put", body, nil)
}

func (c *client) List() ([]api.VersionedKeyValue, error) {
	var values []api.VersionedKeyValue
	err := c.request(http.MethodGet, "/api/list", nil, &values)
	return values, err
}

func (c *client) Reset() error {
	return c.request(http.MethodGet, "/api/reset", nil, nil)
}

func (c *client) request(method, path string, body []byte, result any) error {
	req, err := http.NewRequest(method, c.url+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
		if result != nil {
			return json.NewDecoder(response.Body).Decode(result)
		}
		return nil
	case http.StatusPreconditionRequired:
		return ErrVersionConflict
	default:
		return fmt.Errorf("%s %s: %s", method, path, response.Status)
	}
}
