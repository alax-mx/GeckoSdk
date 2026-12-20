package tw

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const legacyBaseURL = "https://api.twitterapi.io/twitter/"

var G_BASE_URL = legacyBaseURL

func HttpGet(url string, apiKey string) ([]byte, error) {
	return httpGet(http.DefaultClient, G_BASE_URL+url, apiKey, false)
}

func (tut *TwUserTool) get(path string) ([]byte, error) {
	if !tut.blipbird {
		// Keep the raw response behavior of caller-configured gateways.
		base := G_BASE_URL
		return httpGet(http.DefaultClient, base+path, tut.apiKey, base == legacyBaseURL)
	}
	if tut.apiKey == "" {
		return nil, errors.New("missing Blipbird API key")
	}
	client := &http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	body, err := httpGet(client, "https://api.blipbird.com/twitter/"+path, tut.apiKey, true)
	if err != nil {
		return nil, err
	}
	// A missing account can return HTTP 200. Not all result types carry status.
	var result struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if result.Status != STATUS_SUCCESS {
		return nil, errors.New("Blipbird lookup failed")
	}
	return body, nil
}

func httpGet(client *http.Client, endpoint, apiKey string, checkStatus bool) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("X-API-Key", apiKey)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if checkStatus && res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", req.URL.Path, res.StatusCode)
	}
	return io.ReadAll(res.Body)
}
