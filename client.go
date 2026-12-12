// Package redchamber is the RedChamber World API client for Go.
package redchamber

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

// ClientOptions contains options for the client.
type ClientOptions struct {
	BaseURL string
	Timeout time.Duration
}

// Client is the entry point of the RedChamber World API client for Go.
type Client struct {
	apiKey  string
	baseURL string
	http    *resty.Client

	Worlds   *WorldsAPI
	Assets   *AssetsAPI
	Store    *StoreAPI
	Projects *ProjectsAPI
}

// NewClient creates a client.
func NewClient(apiKey string, opts *ClientOptions) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key is required")
	}

	baseURL := "https://api.redchamber.world"
	timeout := 30 * time.Second

	if opts != nil {
		if opts.BaseURL != "" {
			baseURL = opts.BaseURL
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
	}

	httpClient := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(timeout).
		SetHeader("X-API-Key", apiKey).
		SetHeader("Content-Type", "application/json").
		SetHeader("User-Agent", "redchamber-go/1.2.0")

	c := &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		http:    httpClient,
	}

	c.Worlds = &WorldsAPI{client: c}
	c.Assets = &AssetsAPI{client: c}
	c.Store = &StoreAPI{client: c}
	c.Projects = &ProjectsAPI{client: c}

	return c, nil
}

// unexpectedAnswer is what the library's error says of an answer that is not of the type a
// method declares for it.
const unexpectedAnswer = "The API's answer is not what this version of the library expects"

// send performs an HTTP request: the answer, or the error of a request the API refused.
func (c *Client) send(ctx context.Context, method, path string, params map[string]string, body interface{}) (*resty.Response, error) {
	req := c.http.R().SetContext(ctx)

	if params != nil {
		req.SetQueryParams(params)
	}

	if body != nil {
		req.SetBody(body)
	}

	var resp *resty.Response
	var err error

	switch method {
	case http.MethodGet:
		resp, err = req.Get(path)
	case http.MethodPost:
		resp, err = req.Post(path)
	case http.MethodPut:
		resp, err = req.Put(path)
	case http.MethodPatch:
		resp, err = req.Patch(path)
	case http.MethodDelete:
		resp, err = req.Delete(path)
	default:
		return nil, fmt.Errorf("unsupported HTTP method: %s", method)
	}

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		return nil, refusal(resp.StatusCode(), resp.Body(), resp.Header().Get("Retry-After"))
	}

	return resp, nil
}

// request performs an HTTP request and gives the answer's body as it arrived.
func (c *Client) request(ctx context.Context, method, path string, params map[string]string, body interface{}) ([]byte, error) {
	resp, err := c.send(ctx, method, path, params, body)
	if err != nil {
		return nil, err
	}

	return resp.Body(), nil
}

// requestInto performs an HTTP request and decodes the answer's JSON into result. An answer
// that does not fit result is the library's own error, with what did not fit as its cause.
func (c *Client) requestInto(ctx context.Context, method, path string, params map[string]string, body interface{}, result interface{}) error {
	resp, err := c.send(ctx, method, path, params, body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(resp.Body(), result); err != nil {
		return &RedChamberError{
			Message:    unexpectedAnswer,
			StatusCode: resp.StatusCode(),
			Body:       parsed(resp.Body()),
			Err:        err,
		}
	}

	return nil
}

// parsed is a body as JSON data — nil when it is not JSON.
func parsed(body []byte) interface{} {
	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil
	}

	return data
}

// refusal is the error of an answer the API refused. Its message is the answer's own sentence
// ("message", else "detail" when that is a sentence), else the status alone; its code is the
// answer's "error" when it names one. It carries the seconds of the answer's "Retry-After"
// header when that is a number, and the answer's JSON body.
func refusal(status int, body []byte, retryAfter string) error {
	data := parsed(body)
	answer, _ := data.(map[string]interface{})

	message, _ := answer["message"].(string)
	if message == "" {
		message, _ = answer["detail"].(string)
	}
	if message == "" {
		message = fmt.Sprintf("HTTP %d", status)
	}
	code, _ := answer["error"].(string)
	refused := RedChamberError{Message: message, StatusCode: status, Code: code, Body: data}
	if seconds, err := strconv.ParseUint(retryAfter, 10, 31); err == nil {
		wait := int(seconds)
		refused.RetryAfter = &wait
	}

	switch status {
	case http.StatusUnauthorized:
		return &AuthenticationError{RedChamberError: refused}
	case http.StatusTooManyRequests:
		return &RateLimitError{RedChamberError: refused}
	case http.StatusUnprocessableEntity:
		invalid := &ValidationError{RedChamberError: refused}
		listed, _ := answer["errors"].([]interface{})
		for _, item := range listed {
			fault, isObject := item.(map[string]interface{})
			if !isObject {
				continue
			}
			field, _ := fault["field"].(string)
			text, _ := fault["message"].(string)
			invalid.Errors = append(invalid.Errors, FieldError{Field: field, Message: text})
		}
		for at, fault := range invalid.Errors {
			separator := "; "
			if at == 0 {
				separator = ": "
			}
			if fault.Field != "" {
				invalid.Message += separator + fault.Field + ": " + fault.Message
			} else {
				invalid.Message += separator + fault.Message
			}
		}
		return invalid
	}

	return &refused
}
