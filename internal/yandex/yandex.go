package yandex

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

var baseURL = "https://api.music.yandex.net"
var signSalt = "XGRlBW9FXlekgbPrRHuSiA"

// Client represents a Yandex Music API client
type Client struct {
	HTTPClient *http.Client
	Token      string
}

// Track represents a music track
type Track struct {
	ID      json.Number `json:"id"`
	Title   string      `json:"title"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Albums []struct {
		Title string `json:"title"`
	} `json:"albums"`
	DurationMs int  `json:"durationMs"`
	Available  bool `json:"available"`
}

// SearchResult represents the result of a search query
type SearchResult struct {
	Tracks struct {
		Total  int     `json:"total"`
		Tracks []Track `json:"results"`
	} `json:"tracks"`
}

// DownloadInfo represents information about track download options
type DownloadInfo struct {
	Codec         string `json:"codec"`
	BitrateInKbps int    `json:"bitrateInKbps"`
	Gain          bool   `json:"gain"`
	Preview       bool   `json:"preview"`
	DownloadURL   string `json:"downloadInfoUrl"`
	Direct        bool   `json:"direct"`
	DirectLink    string `json:"-"`
}

// NewClient creates a new Yandex Music API client
func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{},
		Token:      "y0__xCBu4-mqveAAhje-AYgoay1phRoh2M3Q7p3mE4sWStvQOd-BNeDjw",
	}
}

// FetchTracks retrieves detailed track information by track IDs
func (c *Client) FetchTracks(trackIds []string) ([]Track, error) {
	endpoint := fmt.Sprintf("%s/tracks", baseURL)

	// Prepare form data
	data := url.Values{}
	data.Set("track-ids", strings.Join(trackIds, ","))

	// Create request
	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", "OAuth "+c.Token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Make the request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	var result struct {
		Result []Track `json:"result"`
	}

	// Debug logging
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, body, "", "\t"); err != nil {
		return nil, fmt.Errorf("test %w", err)
	}
	log.Println(prettyJSON.String())

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return result.Result, nil
}

// Search searches for tracks by query
func (c *Client) Search(query string) (*SearchResult, error) {
	endpoint := fmt.Sprintf("%s/search", baseURL)

	params := url.Values{}
	params.Add("text", query)
	params.Add("type", "track")
	params.Add("page", "0")
	params.Add("nocorrect", "false")

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add query parameters
	req.URL.RawQuery = params.Encode()

	// Add authorization header
	req.Header.Set("Authorization", "OAuth "+c.Token)

	// Make the request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// bodyStr := string(body)
	// log.Println(bodyStr)

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	var result struct {
		Result SearchResult `json:"result"`
	}

	// Debug logging
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, body, "", "\t"); err != nil {
		return nil, fmt.Errorf("test %w", err)
	}
	log.Println(string(prettyJSON.Bytes()))

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &result.Result, nil
}

// GetDownloadInfo retrieves download information for a track
func (c *Client) GetDownloadInfo(trackID string) ([]DownloadInfo, error) {
	endpoint := fmt.Sprintf("%s/tracks/%s/download-info", baseURL, trackID)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authorization header
	req.Header.Set("Authorization", "OAuth "+c.Token)

	// Make the request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	var result struct {
		Result []DownloadInfo `json:"result"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return result.Result, nil
}

// GetDirectLink gets the direct download link from the XML response
func (di *DownloadInfo) GetDirectLink(client *http.Client) (string, error) {
	if di.DirectLink != "" {
		return di.DirectLink, nil
	}

	resp, err := client.Get(di.DownloadURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch download info: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read download info response: %w", err)
	}

	// Parse XML
	var doc struct {
		Host string `xml:"host"`
		Path string `xml:"path"`
		Ts   string `xml:"ts"`
		S    string `xml:"s"`
	}

	if err := xml.Unmarshal(body, &doc); err != nil {
		return "", fmt.Errorf("failed to parse XML: %w", err)
	}

	// Calculate signature
	signStr := signSalt + doc.Path[1:] + doc.S
	sign := fmt.Sprintf("%x", md5.Sum([]byte(signStr)))

	// Build direct link
	directLink := fmt.Sprintf("https://%s/get-mp3/%s/%s%s", doc.Host, sign, doc.Ts, doc.Path)
	di.DirectLink = directLink

	return directLink, nil
}

// DownloadTrack downloads a track by its ID and saves it to the specified filename
func (c *Client) DownloadTrack(trackID, filename, codec string, bitrate int) error {
	// Get download information
	downloadInfos, err := c.GetDownloadInfo(trackID)
	if err != nil {
		return fmt.Errorf("failed to get download info: %w", err)
	}

	// Find the matching download info
	var selectedInfo *DownloadInfo
	for _, info := range downloadInfos {
		if info.Codec == codec && info.BitrateInKbps == bitrate {
			selectedInfo = &info
			break
		}
	}

	if selectedInfo == nil {
		return fmt.Errorf("no download option found for codec %s and bitrate %d", codec, bitrate)
	}

	// Get direct link
	directLink, err := selectedInfo.GetDirectLink(c.HTTPClient)
	if err != nil {
		return fmt.Errorf("failed to get direct link: %w", err)
	}

	// Download the track
	resp, err := c.HTTPClient.Get(directLink)
	if err != nil {
		return fmt.Errorf("failed to download track: %w", err)
	}
	defer resp.Body.Close()

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// Create the file
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy the response body to the file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to save track: %w", err)
	}

	return nil
}

// DownloadTrackBytes downloads a track by its ID and returns the bytes
func (c *Client) DownloadTrackBytes(trackID, codec string, bitrate int) ([]byte, error) {
	// Get download information
	downloadInfos, err := c.GetDownloadInfo(trackID)
	if err != nil {
		return nil, fmt.Errorf("failed to get download info: %w", err)
	}

	// Find the matching download info
	var selectedInfo *DownloadInfo
	for _, info := range downloadInfos {
		if info.Codec == codec && info.BitrateInKbps == bitrate {
			selectedInfo = &info
			break
		}
	}

	if selectedInfo == nil {
		return nil, fmt.Errorf("no download option found for codec %s and bitrate %d", codec, bitrate)
	}

	// Get direct link
	directLink, err := selectedInfo.GetDirectLink(c.HTTPClient)
	if err != nil {
		return nil, fmt.Errorf("failed to get direct link: %w", err)
	}

	// Download the track
	resp, err := c.HTTPClient.Get(directLink)
	if err != nil {
		return nil, fmt.Errorf("failed to download track: %w", err)
	}
	defer resp.Body.Close()

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// Read the response body
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read track data: %w", err)
	}

	return data, nil
}

// UserLikesTracks retrieves tracks liked by the user
func (c *Client) UserLikesTracks() ([]Track, error) {
	endpoint := fmt.Sprintf("%s/users/%s/likes/tracks", baseURL, "me")

	// Create request
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", "OAuth "+c.Token)

	// Make the request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	var result struct {
		Result struct {
			Library struct {
				Tracks []struct {
					ID      string `json:"id"`
					AlbumID string `json:"albumId"`
				} `json:"tracks"`
			} `json:"tracks"`
		} `json:"result"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Extract track IDs
	trackIDs := make([]string, len(result.Result.Library.Tracks))
	for i, track := range result.Result.Library.Tracks {
		if track.AlbumID != "" {
			trackIDs[i] = track.ID + ":" + track.AlbumID
		} else {
			trackIDs[i] = track.ID
		}
	}

	// Fetch detailed track information
	return c.FetchTracks(trackIDs)
}

// PrintTracks prints track information to stdout
func (sr *SearchResult) PrintTracks() {
	fmt.Printf("Found %d tracks:\n", sr.Tracks.Total)
	for i, track := range sr.Tracks.Tracks {
		artistNames := ""
		for j, artist := range track.Artists {
			if j > 0 {
				artistNames += ", "
			}
			artistNames += artist.Name
		}

		albumTitle := ""
		if len(track.Albums) > 0 {
			albumTitle = track.Albums[0].Title
		}

		durationSec := track.DurationMs / 1000
		minutes := durationSec / 60
		seconds := durationSec % 60

		fmt.Printf("%d. %s - %s (%s) [%d:%02d]\n",
			i+1, artistNames, track.Title, albumTitle, minutes, seconds)
	}
}
