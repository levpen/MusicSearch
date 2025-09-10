package soundcloud

import (
	"fmt"
	"net/http"
	"net/url"
)

const (
	baseURL = "https://api.soundcloud.com"
)

type Client struct {
	HTTPClient *http.Client
}

func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{},
	}
}

func (c *Client) Search(query string, limit int) {
	
	endpoint := fmt.Sprintf("%s/tracks", baseURL)

	params := url.Values{}
	params.Add("q", query)
}
