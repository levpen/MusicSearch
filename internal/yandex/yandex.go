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
	ID                             json.Number        `json:"id"`
	Title                          string             `json:"title,omitempty"`
	Available                      bool               `json:"available,omitempty"`
	Artists                        []Artist           `json:"artists,omitempty"`
	Albums                         []Album            `json:"albums,omitempty"`
	AvailableForPremiumUsers       bool               `json:"availableForPremiumUsers,omitempty"`
	LyricsAvailable                bool               `json:"lyricsAvailable,omitempty"`
	PoetryLoverMatches             []PoetryLoverMatch `json:"poetryLoverMatches,omitempty"`
	Best                           bool               `json:"best,omitempty"`
	RealID                         json.Number        `json:"realId,omitempty"`
	OgImage                        string             `json:"ogImage,omitempty"`
	Type                           string             `json:"type,omitempty"`
	CoverURI                       string             `json:"coverUri,omitempty"`
	Major                          *Major             `json:"major,omitempty"`
	DurationMs                     int                `json:"durationMs,omitempty"`
	StorageDir                     string             `json:"storageDir,omitempty"`
	FileSize                       int                `json:"fileSize,omitempty"`
	Substituted                    *Track             `json:"substituted,omitempty"`
	MatchedTrack                   *Track             `json:"matchedTrack,omitempty"`
	Normalization                  *Normalization     `json:"normalization,omitempty"`
	Error                          string             `json:"error,omitempty"`
	CanPublish                     bool               `json:"canPublish,omitempty"`
	State                          string             `json:"state,omitempty"`
	DesiredVisibility              string             `json:"desiredVisibility,omitempty"`
	Filename                       string             `json:"filename,omitempty"`
	UserInfo                       *User              `json:"userInfo,omitempty"`
	MetaData                       *MetaData          `json:"metaData,omitempty"`
	Regions                        []string           `json:"regions,omitempty"`
	AvailableAsRbt                 bool               `json:"availableAsRbt,omitempty"`
	ContentWarning                 string             `json:"contentWarning,omitempty"`
	Explicit                       bool               `json:"explicit,omitempty"`
	PreviewDurationMs              int                `json:"previewDurationMs,omitempty"`
	AvailableFullWithoutPermission bool               `json:"availableFullWithoutPermission,omitempty"`
	Version                        string             `json:"version,omitempty"`
	RememberPosition               bool               `json:"rememberPosition,omitempty"`
	BackgroundVideoUri             string             `json:"backgroundVideoUri,omitempty"`
	ShortDescription               string             `json:"shortDescription,omitempty"`
	IsSuitableForChildren          bool               `json:"isSuitableForChildren,omitempty"`
	TrackSource                    string             `json:"trackSource,omitempty"`
	AvailableForOptions            []string           `json:"availableForOptions,omitempty"`
	R128                           *R128              `json:"r128,omitempty"`
	LyricsInfo                     *LyricsInfo        `json:"lyricsInfo,omitempty"`
	TrackSharingFlag               string             `json:"trackSharingFlag,omitempty"`
}

type PoetryLoverMatch struct {
	// Fields for poetry lover match
	Match string `json:"match,omitempty"`
}

type Major struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type Normalization struct {
	Gain float64 `json:"gain,omitempty"`
	Peak int     `json:"peak,omitempty"`
}

type R128 struct {
	I  float64 `json:"i,omitempty"`
	Tp float64 `json:"tp,omitempty"`
}

type LyricsInfo struct {
	HasAvailableSyncLyrics bool `json:"hasAvailableSyncLyrics,omitempty"`
	HasAvailableTextLyrics bool `json:"hasAvailableTextLyrics,omitempty"`
}

type MetaData struct {
	Album    string `json:"album,omitempty"`
	Volume   int    `json:"volume,omitempty"`
	Year     int    `json:"year,omitempty"`
	Number   int    `json:"number,omitempty"`
	Genre    string `json:"genre,omitempty"`
	Lyricist string `json:"lyricist,omitempty"`
	Version  string `json:"version,omitempty"`
	Composer string `json:"composer,omitempty"`
}

type Album struct {
	ID                       json.Number    `json:"id"`
	Error                    string         `json:"error,omitempty"`
	Title                    string         `json:"title"`
	TrackCount               int            `json:"trackCount,omitempty"`
	Artists                  []Artist       `json:"artists,omitempty"`
	Labels                   []interface{}  `json:"labels,omitempty"` // Can be Label objects or strings
	Available                bool           `json:"available,omitempty"`
	AvailableForPremiumUsers bool           `json:"availableForPremiumUsers,omitempty"`
	Version                  string         `json:"version,omitempty"`
	CoverURI                 string         `json:"coverUri,omitempty"`
	ContentWarning           string         `json:"contentWarning,omitempty"`
	OriginalReleaseYear      int            `json:"originalReleaseYear,omitempty"`
	Genre                    string         `json:"genre,omitempty"`
	TextColor                string         `json:"textColor,omitempty"`
	ShortDescription         string         `json:"shortDescription,omitempty"`
	Description              string         `json:"description,omitempty"`
	IsPremiere               bool           `json:"isPremiere,omitempty"`
	IsBanner                 bool           `json:"isBanner,omitempty"`
	MetaType                 string         `json:"metaType,omitempty"`
	StorageDir               string         `json:"storageDir,omitempty"`
	OgImage                  string         `json:"ogImage,omitempty"`
	Recent                   bool           `json:"recent,omitempty"`
	VeryImportant            bool           `json:"veryImportant,omitempty"`
	AvailableForMobile       bool           `json:"availableForMobile,omitempty"`
	AvailablePartially       bool           `json:"availablePartially,omitempty"`
	Bests                    []int          `json:"bests,omitempty"`
	Duplicates               []Album        `json:"duplicates,omitempty"`
	Prerolls                 []interface{}  `json:"prerolls,omitempty"`
	Volumes                  [][]Track      `json:"volumes,omitempty"` // Volumes contain tracks organized by discs
	Year                     int            `json:"year,omitempty"`
	ReleaseDate              string         `json:"releaseDate,omitempty"`
	Type                     string         `json:"type,omitempty"`
	TrackPosition            *TrackPosition `json:"trackPosition,omitempty"`
	Regions                  []string       `json:"regions,omitempty"`
	AvailableAsRbt           bool           `json:"availableAsRbt,omitempty"`
	LyricsAvailable          bool           `json:"lyricsAvailable,omitempty"`
	RememberPosition         bool           `json:"rememberPosition,omitempty"`
	Albums                   []Album        `json:"albums,omitempty"`
	DurationMs               int            `json:"durationMs,omitempty"`
	Explicit                 bool           `json:"explicit,omitempty"`
	StartDate                string         `json:"startDate,omitempty"`
	LikesCount               int            `json:"likesCount,omitempty"`
	Deprecation              *Deprecation   `json:"deprecation,omitempty"`
	AvailableRegions         []string       `json:"availableRegions,omitempty"`
	AvailableForOptions      []string       `json:"availableForOptions,omitempty"`
}

type Artist struct {
	ID                  json.Number   `json:"id"`
	Error               string        `json:"error,omitempty"`
	Reason              string        `json:"reason,omitempty"`
	Name                string        `json:"name"`
	Cover               *Cover        `json:"cover,omitempty"`
	Various             bool          `json:"various,omitempty"`
	Composer            bool          `json:"composer,omitempty"`
	Genres              []string      `json:"genres,omitempty"`
	OgImage             string        `json:"ogImage,omitempty"`
	OpImage             string        `json:"opImage,omitempty"`
	Counts              *Counts       `json:"counts,omitempty"`
	Available           bool          `json:"available,omitempty"`
	Ratings             *Ratings      `json:"ratings,omitempty"`
	Links               []Link        `json:"links,omitempty"`
	TicketsAvailable    bool          `json:"ticketsAvailable,omitempty"`
	LikesCount          int           `json:"likesCount,omitempty"`
	PopularTracks       []Track       `json:"popularTracks,omitempty"`
	Regions             []string      `json:"regions,omitempty"`
	Decomposed          []interface{} `json:"decomposed,omitempty"` // Can contain strings and Artist objects
	HandMadeDescription string        `json:"handMadeDescription,omitempty"`
	Description         *Description  `json:"description,omitempty"`
	Countries           []string      `json:"countries,omitempty"`
	EnWikipediaLink     string        `json:"enWikipediaLink,omitempty"`
	DbAliases           []string      `json:"dbAliases,omitempty"`
	InitDate            string        `json:"initDate,omitempty"`
	EndDate             string        `json:"endDate,omitempty"`
	YaMoneyId           string        `json:"yaMoneyId,omitempty"`
}

type Cover struct {
	Type     string   `json:"type,omitempty"`
	Uri      string   `json:"uri,omitempty"`
	ItemsUri []string `json:"itemsUri,omitempty"`
	Custom   bool     `json:"custom,omitempty"`
}

type Counts struct {
	Tracks       int `json:"tracks,omitempty"`
	DirectAlbums int `json:"directAlbums,omitempty"`
	AlsoAlbums   int `json:"alsoAlbums,omitempty"`
	AlsoTracks   int `json:"alsoTracks,omitempty"`
}

type Ratings struct {
	Week    int `json:"week,omitempty"`
	Month   int `json:"month,omitempty"`
	Overall int `json:"overall,omitempty"`
}

type Link struct {
	Title string `json:"title,omitempty"`
	Href  string `json:"href,omitempty"`
	Type  string `json:"type,omitempty"`
}

type Description struct {
	Text   string `json:"text,omitempty"`
	Url    string `json:"url,omitempty"`
	Uri    string `json:"uri,omitempty"`
	Image  string `json:"image,omitempty"`
	Source string `json:"source,omitempty"`
}

type TrackPosition struct {
	Disc  int `json:"disc"`
	Track int `json:"track"`
}

type Deprecation struct {
	Reason string `json:"reason"`
}

type Label struct {
	ID   json.Number `json:"id"`
	Name string      `json:"name"`
}

type Playlist struct {
	ID                    json.Number      `json:"id"`
	Owner                 *User            `json:"owner,omitempty"`
	Cover                 *Cover           `json:"cover,omitempty"`
	MadeFor               *MadeFor         `json:"madeFor,omitempty"`
	PlayCounter           *PlayCounter     `json:"playCounter,omitempty"`
	PlaylistAbsence       *PlaylistAbsence `json:"playlistAbsence,omitempty"`
	UID                   int              `json:"uid,omitempty"`
	Kind                  int              `json:"kind,omitempty"`
	Title                 string           `json:"title,omitempty"`
	TrackCount            int              `json:"trackCount,omitempty"`
	Tags                  []interface{}    `json:"tags,omitempty"`
	Revision              int              `json:"revision,omitempty"`
	Snapshot              int              `json:"snapshot,omitempty"`
	Visibility            string           `json:"visibility,omitempty"`
	Collective            bool             `json:"collective,omitempty"`
	URLPart               string           `json:"urlPart,omitempty"`
	Created               string           `json:"created,omitempty"`
	Modified              string           `json:"modified,omitempty"`
	Available             bool             `json:"available,omitempty"`
	IsBanner              bool             `json:"isBanner,omitempty"`
	IsPremiere            bool             `json:"isPremiere,omitempty"`
	DurationMs            int              `json:"durationMs,omitempty"`
	OgImage               string           `json:"ogImage,omitempty"`
	OgTitle               string           `json:"ogTitle,omitempty"`
	OgDescription         string           `json:"ogDescription,omitempty"`
	Image                 string           `json:"image,omitempty"`
	CoverWithoutText      *Cover           `json:"coverWithoutText,omitempty"`
	Contest               *Contest         `json:"contest,omitempty"`
	BackgroundColor       string           `json:"backgroundColor,omitempty"`
	TextColor             string           `json:"textColor,omitempty"`
	IDForFrom             string           `json:"idForFrom,omitempty"`
	DummyDescription      string           `json:"dummyDescription,omitempty"`
	DummyPageDescription  string           `json:"dummyPageDescription,omitempty"`
	DummyCover            *Cover           `json:"dummyCover,omitempty"`
	DummyRolloverCover    *Cover           `json:"dummyRolloverCover,omitempty"`
	OgData                *OpenGraphData   `json:"ogData,omitempty"`
	Branding              *Brand           `json:"branding,omitempty"`
	MetrikaID             int              `json:"metrikaId,omitempty"`
	Coauthors             []int            `json:"coauthors,omitempty"`
	TopArtist             []Artist         `json:"topArtist,omitempty"`
	RecentTracks          []TrackID        `json:"recentTracks,omitempty"`
	Tracks                []TrackShort     `json:"tracks,omitempty"`
	Prerolls              []interface{}    `json:"prerolls,omitempty"`
	LikesCount            int              `json:"likesCount,omitempty"`
	SimilarPlaylists      []Playlist       `json:"similarPlaylists,omitempty"`
	LastOwnerPlaylists    []Playlist       `json:"lastOwnerPlaylists,omitempty"`
	GeneratedPlaylistType string           `json:"generatedPlaylistType,omitempty"`
	AnimatedCoverURI      string           `json:"animatedCoverUri,omitempty"`
	EverPlayed            bool             `json:"everPlayed,omitempty"`
	Description           string           `json:"description,omitempty"`
	DescriptionFormatted  string           `json:"descriptionFormatted,omitempty"`
	PlaylistUUID          string           `json:"playlistUuid,omitempty"`
	Type                  string           `json:"type,omitempty"`
	Ready                 bool             `json:"ready,omitempty"`
	IsForFrom             interface{}      `json:"isForFrom,omitempty"`
	Regions               interface{}      `json:"regions,omitempty"`
	CustomWave            *CustomWave      `json:"customWave,omitempty"`
	Pager                 *Pager           `json:"pager,omitempty"`
}

type User struct {
	UID              int    `json:"uid,omitempty"`
	Login            string `json:"login,omitempty"`
	Name             string `json:"name,omitempty"`
	FullName         string `json:"fullName,omitempty"`
	FirstName        string `json:"firstName,omitempty"`
	SecondName       string `json:"secondName,omitempty"`
	DisplayName      string `json:"displayName,omitempty"`
	RealName         string `json:"realName,omitempty"`
	Birthday         string `json:"birthday,omitempty"`
	Region           int    `json:"region,omitempty"`
	Language         string `json:"language,omitempty"`
	Gender           string `json:"gender,omitempty"`
	ServiceAvailable bool   `json:"serviceAvailable,omitempty"`
	Country          string `json:"country,omitempty"`
	IsSubscribed     bool   `json:"isSubscribed,omitempty"`
}

type MadeFor struct {
	User        *User  `json:"user,omitempty"`
	Timestamp   string `json:"timestamp,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type PlayCounter struct {
	Value       int    `json:"value,omitempty"`
	Description string `json:"description,omitempty"`
}

type PlaylistAbsence struct {
	Kind   int    `json:"kind,omitempty"`
	Reason string `json:"reason,omitempty"`
}

type OpenGraphData struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Image       string `json:"image,omitempty"`
}

type Brand struct {
	BackgroundImageURI string `json:"backgroundImageUri,omitempty"`
	Replica            string `json:"replica,omitempty"`
	TextColor          string `json:"textColor,omitempty"`
}

type Contest struct {
	Active      bool   `json:"active,omitempty"`
	Description string `json:"description,omitempty"`
	Image       string `json:"image,omitempty"`
	Title       string `json:"title,omitempty"`
	URL         string `json:"url,omitempty"`
}

type TrackID struct {
	ID      string `json:"id,omitempty"`
	AlbumID string `json:"albumId,omitempty"`
}

type TrackShort struct {
	ID         string `json:"id,omitempty"`
	TrackID    string `json:"trackId,omitempty"`
	AlbumID    string `json:"albumId,omitempty"`
	PlaylistID string `json:"playlistId,omitempty"`
	Order      int    `json:"order,omitempty"`
	Timestamp  string `json:"timestamp,omitempty"`
	Recent     bool   `json:"recent,omitempty"`
	Track      *Track `json:"track,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

type CustomWave struct {
	// Fields for custom wave
	Active      bool   `json:"active,omitempty"`
	Description string `json:"description,omitempty"`
	Image       string `json:"image,omitempty"`
	Title       string `json:"title,omitempty"`
}

type Pager struct {
	Page  int `json:"page,omitempty"`
	Total int `json:"total,omitempty"`
	Size  int `json:"size,omitempty"`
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
	GetID() json.Number
}

func (obj Track) GetID() json.Number {
	return obj.ID
}

func (obj Album) GetID() json.Number {
	return obj.ID
}

func (obj Artist) GetID() json.Number {
	return obj.ID
}

func (obj Playlist) GetID() json.Number {
	return obj.ID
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

func (c *Client) PlaylistsList(playlistIds []string) ([]Playlist, error) {
	return getMusicObjects[Playlist](c, "album", playlistIds)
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

// DownloadAlbum downloads all tracks in an album by its ID to a specified directory
func (c *Client) DownloadAlbum(albumID string, directory, codec string, bitrate int) error {
	// Get album information
	album, err := c.AlbumWithTracks(albumID)
	if err != nil {
		return fmt.Errorf("failed to get album info: %w", err)
	}

	// Create directory if it doesn't exist
	if _, err := os.Stat(directory); os.IsNotExist(err) {
		err := os.MkdirAll(directory, os.ModePerm)
		if err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Download each track in the volumes
	trackCount := 0
	for _, volume := range album.Volumes {
		for _, track := range volume {
			// Generate filename with track number and title
			trackCount++
			artistNames := ""
			for i, artist := range track.Artists {
				if i > 0 {
					artistNames += " & "
				}
				artistNames += artist.Name
			}

			// Clean up track title for filename
			cleanTitle := strings.ReplaceAll(track.Title, "/", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, "\\", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, ":", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, "*", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, "?", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, "\"", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, "<", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, ">", "_")
			cleanTitle = strings.ReplaceAll(cleanTitle, "|", "_")

			// Format track number with leading zero
			trackNumber := fmt.Sprintf("%02d", trackCount)
			filename := fmt.Sprintf("%s/%s - %s - %s.mp3", directory, trackNumber, artistNames, cleanTitle)

			// Download the track
			err := c.DownloadTrack(track.ID.String(), filename, codec, bitrate)
			if err != nil {
				log.Printf("Failed to download track %s: %v", track.Title, err)
				continue // Continue with the next track instead of failing completely
			}

			log.Printf("Successfully downloaded track: %s", filename)
		}
	}

	return nil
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

func (c *Client) getLikes(objectType string, params *url.Values) (json.RawMessage, error) {
	if c.UserID == "" {
		return nil, fmt.Errorf("user ID is not set, please initialize the client properly")
	}

	endpoint := fmt.Sprintf("%s/users/%s/likes/%ss", baseURL, c.UserID, objectType)

	resp, err := c.get(endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked %ss: %w", objectType, err)
	}
	return resp, nil
}

func getLikesMusicObjects[T MusicObject](c *Client, objectType string, params *url.Values) ([]string, error) {
	resp, err := c.getLikes(objectType, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked %ss: %w", objectType, err)
	}

	var musicObjects []T
	if objectType == "track" {
		var trackLibrary struct {
			Library struct {
				Tracks []T `json:"tracks"`
			} `json:"library"`
		}
		if err := json.Unmarshal(resp, &trackLibrary); err != nil {
			return nil, fmt.Errorf("failed to parse JSON response: %w", err)
		}
		musicObjects = trackLibrary.Library.Tracks
	} else {
		if err := json.Unmarshal(resp, &musicObjects); err != nil {
			return nil, fmt.Errorf("failed to parse JSON response: %w", err)
		}
	}

	ids := make([]string, len(musicObjects))
	for i, obj := range musicObjects {
		ids[i] = obj.GetID().String()
	}

	return ids, nil
}

// UserLikesTracks retrieves tracks liked by the user
func (c *Client) UserLikesTracks() ([]Track, error) {
	trackIds, err := getLikesMusicObjects[Track](c, "track", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked tracks: %w", err)
	}

	return c.Tracks(trackIds)
}

func (c *Client) UserLikesAlbums(rich bool) ([]Album, error) {
	params := url.Values{}
	params.Add("rich", fmt.Sprintf("%t", rich))
	albumIds, err := getLikesMusicObjects[Album](c, "album", &params)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked albums: %w", err)
	}

	return c.Albums(albumIds)
}

func (c *Client) UserLikesArtists() ([]Artist, error) {
	artistIds, err := getLikesMusicObjects[Artist](c, "artist", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked artists: %w", err)
	}

	return c.Artists(artistIds)
}

func (c *Client) UserLikesPlaylists() ([]Playlist, error) {
	playlistIds, err := getLikesMusicObjects[Playlist](c, "playlist", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked playlists: %w", err)
	}

	return c.PlaylistsList(playlistIds)
}

func (c *Client) likeAction(objectType string, ids []string, remove bool) (bool, error) {
	if c.UserID == "" {
		return false, fmt.Errorf("user ID is not set, please initialize the client properly")
	}

	action := "add-multiple"
	if remove {
		action = "remove"
	}
	endpoint := fmt.Sprintf("%s/users/%s/likes/%ss/%s", baseURL, c.UserID, objectType, action)

	data := url.Values{}
	data.Set(fmt.Sprintf("%sIds", objectType), strings.Join(ids, ","))

	_, err := c.post(endpoint, &data)
	if err != nil {
		return false, fmt.Errorf("failed to like %s: %w", objectType, err)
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

func (c *Client) UserLikesArtistsAdd(artistIds []string) (bool, error) {
	return c.likeAction("artist", artistIds, false)
}

func (c *Client) UserLikesArtistsRemove(artistIds []string) (bool, error) {
	return c.likeAction("artist", artistIds, true)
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

func (c *Client) AlbumWithTracks(albumId string) (Album, error) {
	endpoint := fmt.Sprintf("%s/albums/%s/with-tracks", baseURL, albumId)
	resp, err := c.get(endpoint, nil)
	if err != nil {
		return Album{}, fmt.Errorf("failed to get album tracks: %w", err)
	}

	var result Album
	if err := json.Unmarshal(resp, &result); err != nil {
		return Album{}, fmt.Errorf("failed to parse JSON response: %w", err)
	}
	return result, nil
}
