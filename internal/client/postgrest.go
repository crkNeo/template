package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type PostgRESTClient struct {
	baseURL string
	client  *http.Client
}

func NewPostgREST(baseURL string) *PostgRESTClient {
	return &PostgRESTClient{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

// Get performs a GET request to PostgREST
// Example: Get("/users", map[string]string{"id": "eq.1"})
func (c *PostgRESTClient) Get(endpoint string, filters map[string]string) ([]byte, error) {
	reqURL := c.baseURL + endpoint

	// Add query parameters
	if len(filters) > 0 {
		params := url.Values{}
		for key, value := range filters {
			params.Add(key, value)
		}
		reqURL += "?" + params.Encode()
	}

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("postgrest error: %s - %s", resp.Status, string(body))
	}

	return body, nil
}

// GetSingle performs a GET request and expects a single object
// Automatically adds "limit=1" header
func (c *PostgRESTClient) GetSingle(endpoint string, filters map[string]string) ([]byte, error) {
	reqURL := c.baseURL + endpoint

	if len(filters) > 0 {
		params := url.Values{}
		for key, value := range filters {
			params.Add(key, value)
		}
		reqURL += "?" + params.Encode()
	}

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.pgrst.object+json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("record not found")
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("postgrest error: %s - %s", resp.Status, string(body))
	}

	return body, nil
}

// Post performs a POST request to PostgREST
func (c *PostgRESTClient) Post(endpoint string, data interface{}) ([]byte, error) {
	reqURL := c.baseURL + endpoint

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", reqURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("postgrest error: %s - %s", resp.Status, string(body))
	}

	return body, nil
}

// Patch performs a PATCH request to PostgREST
func (c *PostgRESTClient) Patch(endpoint string, filters map[string]string, data interface{}) ([]byte, error) {
	reqURL := c.baseURL + endpoint

	if len(filters) > 0 {
		params := url.Values{}
		for key, value := range filters {
			params.Add(key, value)
		}
		reqURL += "?" + params.Encode()
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PATCH", reqURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("postgrest error: %s - %s", resp.Status, string(body))
	}

	return body, nil
}

// Delete performs a DELETE request to PostgREST
func (c *PostgRESTClient) Delete(endpoint string, filters map[string]string) error {
	reqURL := c.baseURL + endpoint

	if len(filters) > 0 {
		params := url.Values{}
		for key, value := range filters {
			params.Add(key, value)
		}
		reqURL += "?" + params.Encode()
	}

	req, err := http.NewRequest("DELETE", reqURL, nil)
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("postgrest error: %s - %s", resp.Status, string(body))
	}

	return nil
}

// WithAuth adds Authorization header to the request
func (c *PostgRESTClient) WithAuth(token string) *PostgRESTClient {
	// Create a new client with auth header
	transport := &authTransport{
		token:     token,
		transport: http.DefaultTransport,
	}

	return &PostgRESTClient{
		baseURL: c.baseURL,
		client:  &http.Client{Transport: transport},
	}
}

type authTransport struct {
	token     string
	transport http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.transport.RoundTrip(req)
}
