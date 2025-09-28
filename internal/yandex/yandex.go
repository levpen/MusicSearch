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
	UserID     string
	Account    *Account
}

// Track represents a music track
type Track struct {
	ID         json.Number `json:"id"`
	Title      string      `json:"title"`
	Artists    []Artist    `json:"artists"`
	Albums     []Album     `json:"albums"`
	DurationMs int         `json:"durationMs"`
	Available  bool        `json:"available"`
}

type Album struct {
	ID    json.Number `json:"id"`
	Title string      `json:"title"`
}

type Artist struct {
	ID   json.Number `json:"id"`
	Name string      `json:"name"`
}

type Playlist struct {
	ID json.Number `json:"id"`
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

// Account represents user account information
type Account struct {
	UID       int    `json:"uid"`
	Login     string `json:"login"`
	FullName  string `json:"full_name"`
	FirstName string `json:"first_name"`
	LastName  string `json:"second_name"`
}

type MusicObject interface {
	Track | Album | Artist | Playlist
}

// NewClient creates a new Yandex Music API client
func NewClient() (*Client, error) {
	client := &Client{
		HTTPClient: &http.Client{},
		Token:      "y0__xCBu4-mqveAAhje-AYgoay1phRoh2M3Q7p3mE4sWStvQOd-BNeDjw",
	}

	// Initialize account status to get user ID
	account, err := client.AccountStatus()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize account status: %w", err)
	}

	client.UserID = fmt.Sprintf("%d", account.UID)
	client.Account = account
	return client, nil
}

func (c *Client) get(endpoint string, params *url.Values) (json.RawMessage, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add query parameters
	if params != nil {
		req.URL.RawQuery = params.Encode()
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

	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, body, "", "\t"); err != nil {
		return nil, fmt.Errorf("test %w", err)
	}
	log.Println(prettyJSON.String())

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Result json.RawMessage `json:"result"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return result.Result, nil
}

func (c *Client) post(endpoint string, data *url.Values) (json.RawMessage, error) {
	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add query parameters
	if data != nil {
		req.URL.RawQuery = (*data).Encode()
	}

	// Add authorization header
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

	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, body, "", "\t"); err != nil {
		return nil, fmt.Errorf("test %w", err)
	}
	log.Println(prettyJSON.String())

	// Check for non-200 status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Result json.RawMessage `json:"result"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return result.Result, nil
}

// AccountStatus retrieves account status information
func (c *Client) AccountStatus() (*Account, error) {
	endpoint := fmt.Sprintf("%s/account/status", baseURL)

	resp, err := c.get(endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get accout status: %w", err)
	}

	// Parse JSON response
	var result struct {
		Account Account `json:"account"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &result.Account, nil
}

// getList retrieves detailed MusicObject information by IDs
func (c *Client) getList(objectType string, ids []string) (json.RawMessage, error) {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("%s/%ss", baseURL, objectType))
	if objectType == "playlist" {
		builder.WriteString("/list")
	}
	endpoint := builder.String()

	// Prepare form data
	data := url.Values{}
	data.Set(fmt.Sprintf("%s-ids", objectType), strings.Join(ids, ","))

	resp, err := c.post(endpoint, &data)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %ss: %w", objectType, err)
	}
	return resp, nil
}

func getMusicObjects[T any](c *Client, objectType string, ids []string) ([]T, error) {
	resp, err := c.getList(objectType, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to get %s list: %w", objectType, err)
	}

	var result []T
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return result, nil
}

func (c *Client) Tracks(trackIds []string) ([]Track, error) {
	return getMusicObjects[Track](c, "track", trackIds)
}

func (c *Client) Albums(albumIds []string) ([]Album, error) {
	return getMusicObjects[Album](c, "album", albumIds)
}

func (c *Client) Artists(artistIds []string) ([]Artist, error) {
	return getMusicObjects[Artist](c, "artist", artistIds)
}

func (c *Client) PlaylistsList(playlistIds []string) ([]Album, error) {
	return getMusicObjects[Album](c, "album", playlistIds)
}

// Search searches for tracks by query
func (c *Client) Search(query string) (*SearchResult, error) {
	endpoint := fmt.Sprintf("%s/search", baseURL)

	params := url.Values{}
	params.Add("text", query)
	params.Add("type", "track")
	params.Add("page", "0")
	params.Add("nocorrect", "false")

	resp, err := c.get(endpoint, &params)
	if err != nil {
		return nil, fmt.Errorf("failed to get search results: %w", err)
	}

	// Parse JSON response
	var result SearchResult

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &result, nil
}

// GetDownloadInfo retrieves download information for a track
func (c *Client) GetDownloadInfo(trackID string) ([]DownloadInfo, error) {
	endpoint := fmt.Sprintf("%s/tracks/%s/download-info", baseURL, trackID)

	resp, err := c.get(endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get download info: %w", err)
	}

	// Parse JSON response
	var result []DownloadInfo

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return result, nil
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

// PlayAudio sends the current state of the playing track
func (c *Client) PlayAudio(
	trackID string,
	from string,
	albumID string,
	playlistID string,
	fromCache bool,
	playID string,
	uid string,
	timestamp string,
	trackLengthSeconds int,
	totalPlayedSeconds int,
	endPositionSeconds int,
	clientNow string,
) (bool, error) {
	endpoint := fmt.Sprintf("%s/play-audio", baseURL)

	// If uid is not provided, use the client's user ID
	if uid == "" && c.UserID != "" {
		uid = c.UserID
	}

	// Prepare form data
	data := url.Values{}
	data.Set("track-id", trackID)
	data.Set("from-cache", fmt.Sprintf("%t", fromCache))
	data.Set("from", from)
	data.Set("play-id", playID)
	data.Set("uid", uid)
	data.Set("timestamp", timestamp)
	data.Set("track-length-seconds", fmt.Sprintf("%d", trackLengthSeconds))
	data.Set("total-played-seconds", fmt.Sprintf("%d", totalPlayedSeconds))
	data.Set("end-position-seconds", fmt.Sprintf("%d", endPositionSeconds))
	data.Set("album-id", albumID)
	data.Set("playlist-id", playlistID)
	data.Set("client-now", clientNow)

	_, err := c.post(endpoint, &data)
	if err != nil {
		return false, fmt.Errorf("failed to play audio: %w", err)
	}
	// Create request
	// req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	// if err != nil {
	// 	return false, fmt.Errorf("failed to create request: %w", err)
	// }

	// // Set headers
	// req.Header.Set("Authorization", "OAuth "+c.Token)
	// req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// // Make the request
	// resp, err := c.HTTPClient.Do(req)
	// if err != nil {
	// 	return false, fmt.Errorf("failed to make request: %w", err)
	// }
	// defer resp.Body.Close()

	// // Read response body
	// body, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	return false, fmt.Errorf("failed to read response body: %w", err)
	// }

	// // Check for non-200 status code
	// if resp.StatusCode != http.StatusOK {
	// 	return false, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	// }

	// Check if the response is "ok"
	// result := string(body)
	return true, nil
}

// UserLikesTracks retrieves tracks liked by the user
func (c *Client) UserLikesTracks() ([]Track, error) {
	// Ensure we have a user ID
	if c.UserID == "" {
		return nil, fmt.Errorf("user ID is not set, please initialize the client properly")
	}

	endpoint := fmt.Sprintf("%s/users/%s/likes/tracks", baseURL, c.UserID)

	resp, err := c.get(endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked tracks: %w", err)
	}

	// Parse JSON response
	var result struct {
		Library struct {
			Tracks []struct {
				ID      string `json:"id"`
				AlbumID string `json:"albumId"`
			} `json:"tracks"`
		} `json:"library"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Extract track IDs
	trackIDs := make([]string, len(result.Library.Tracks))
	for i, track := range result.Library.Tracks {
		if track.AlbumID != "" {
			trackIDs[i] = track.ID + ":" + track.AlbumID
		} else {
			trackIDs[i] = track.ID
		}
	}

	// Fetch detailed track information
	return c.Tracks(trackIDs)
}

func (c *Client) likeAction(objectType string, ids []string, remove bool) (bool, error) {
	if c.UserID == "" {
		return false, fmt.Errorf("user ID is not set, please initialize the client properly")
	}

	action := "add-multiple"
	if remove {
		action = "remove"
	}
	endpoint := fmt.Sprintf("%s/users/%s/%ss/tracks/%s", baseURL, c.UserID, objectType, action)

	data := url.Values{}
	data.Set("trackIds", strings.Join(ids, ","))

	_, err := c.post(endpoint, &data)
	if err != nil {
		return false, fmt.Errorf("failed to like tracks: %w", err)
	}

	return true, nil
}

func (c *Client) UserLikesTracksAdd(trackIds []string) (bool, error) {
	return c.likeAction("track", trackIds, false)
}

func (c *Client) UserLikesTracksRemove(trackIds []string) (bool, error) {
	return c.likeAction("track", trackIds, true)
}

func (c *Client) UserLikesAlbumsAdd(albumIds []string) (bool, error) {
	return c.likeAction("album", albumIds, false)
}

func (c *Client) UserLikesAlbumsRemove(albumIds []string) (bool, error) {
	return c.likeAction("album", albumIds, true)
}

func (c *Client) UserLikesPlaylistsAdd(playlistIds []string) (bool, error) {
	return c.likeAction("playlist", playlistIds, false)
}

func (c *Client) UserLikesPlaylistsRemove(playlistIds []string) (bool, error) {
	return c.likeAction("playlist", playlistIds, true)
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
