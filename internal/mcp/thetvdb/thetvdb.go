package thetvdb

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const (
	baseURL = "https://api4.thetvdb.com/v4"
)

// Client is a client for TheTVDB API.
type Client struct {
	apiKey     string
	pin        string
	token      string
	httpClient *http.Client
}

// NewClient creates a new TheTVDB API client.
func NewClient(apiKey, pin string) *Client {
	return &Client{
		apiKey: apiKey,
		pin:    pin,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Login authenticates the client and gets a token.
func (c *Client) Login() error {
	loginData := struct {
		APIKey string `json:"apikey"`
		Pin    string `json:"pin,omitempty"`
	}{
		APIKey: c.apiKey,
		Pin:    c.pin,
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(loginData); err != nil {
		return fmt.Errorf("failed to encode login data: %w", err)
	}

	resp, err := c.httpClient.Post(baseURL+"/login", "application/json", &buf)
	if err != nil {
		return fmt.Errorf("failed to make login request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login failed with status: %s", resp.Status)
	}

	var loginResponse struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&loginResponse); err != nil {
		return fmt.Errorf("failed to decode login response: %w", err)
	}

	c.token = loginResponse.Data.Token
	return nil
}

func (c *Client) get(path string, params url.Values, v interface{}) error {
	u, err := url.Parse(baseURL + path)
	if err != nil {
		return err
	}
	if params != nil {
		u.RawQuery = params.Encode()
	}

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request failed with status: %s", resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(v)
}

// SearchResult represents a single search result.
type SearchResult struct {
	Object   map[string]interface{} `json:"object"`
	Type     string                 `json:"type"`
	Score    float64                `json:"score"`
	Name     string                 `json:"name"`
	TvdbID   string                 `json:"tvdb_id"`
	IsLocked bool                   `json:"is_locked"`
	Language string                 `json:"language"`
}

// Search searches for a series.
func (c *Client) Search(query string) ([]SearchResult, error) {
	params := url.Values{}
	params.Add("query", query)

	var resp struct {
		Data []SearchResult `json:"data"`
	}

	if err := c.get("/search", params, &resp); err != nil {
		return nil, err
	}

	return resp.Data, nil
}

// Series represents a series.
type Series struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Slug         string   `json:"slug"`
	Image        string   `json:"image"`
	NameOriginal string   `json:"name_original"`
	Aliases      []string `json:"aliases"`
	Score        float64  `json:"score"`
}

// GetSeries returns a series.
func (c *Client) GetSeries(id int) (*Series, error) {
	var resp struct {
		Data Series `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/series/%d", id), nil, &resp); err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

// Movie represents a movie.
type Movie struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Slug    string   `json:"slug"`
	Image   string   `json:"image"`
	Aliases []string `json:"aliases"`
	Score   float64  `json:"score"`
}

// GetMovie returns a movie.
func (c *Client) GetMovie(id int) (*Movie, error) {
	var resp struct {
		Data Movie `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/movies/%d", id), nil, &resp); err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

// Episode represents an episode.
type Episode struct {
	ID       int    `json:"id"`
	SeriesID int    `json:"seriesId"`
	Name     string `json:"name"`
	Season   int    `json:"seasonNumber"`
	Number   int    `json:"number"`
	Absolute int    `json:"absoluteNumber"`
}

// GetEpisode returns an episode.
func (c *Client) GetEpisode(id int) (*Episode, error) {
	var resp struct {
		Data Episode `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/episodes/%d", id), nil, &resp); err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

// SeriesExtended is a series with extended information.
type SeriesExtended struct {
	Series
	Artworks []Artwork `json:"artworks"`
	Episodes []Episode `json:"episodes"`
}

// GetSeriesExtended returns a series with extended information.
func (c *Client) GetSeriesExtended(id int) (*SeriesExtended, error) {
	var resp struct {
		Data SeriesExtended `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/series/%d/extended", id), nil, &resp); err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

// MovieExtended is a movie with extended information.
type MovieExtended struct {
	Movie
	Artworks []Artwork `json:"artworks"`
	Actors   []People  `json:"actors"`
}

// GetMovieExtended returns a movie with extended information.
func (c *Client) GetMovieExtended(id int) (*MovieExtended, error) {
	var resp struct {
		Data MovieExtended `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/movies/%d/extended", id), nil, &resp); err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

// EpisodeExtended is an episode with extended information.
type EpisodeExtended struct {
	Episode
	Series   Series   `json:"series"`
	Artworks []Artwork `json:"artworks"`
}

// GetEpisodeExtended returns an episode with extended information.
func (c *Client) GetEpisodeExtended(id int) (*EpisodeExtended, error) {
	var resp struct {
		Data EpisodeExtended `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/episodes/%d/extended", id), nil, &resp); err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

// Artwork is an artwork.
type Artwork struct {
	ID       int    `json:"id"`
	Image    string `json:"image"`
	Language string `json:"language"`
	Type     int    `json:"type"`
	Score    int    `json:"score"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// GetArtworks returns artworks for a series.
func (c *Client) GetArtworks(seriesID int) ([]Artwork, error) {
	var resp struct {
		Data []Artwork `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/series/%d/artworks", seriesID), nil, &resp); err != nil {
		return nil, err
	}

	return resp.Data, nil
}

// People is a person.
type People struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Image    string `json:"image"`
	Role     string `json:"role"`
	SeriesID int    `json:"seriesId"`
}

// GetPeople returns people for a series.
func (c *Client) GetPeople(seriesID int) ([]People, error) {
	var resp struct {
		Data []People `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/series/%d/people", seriesID), nil, &resp); err != nil {
		return nil, err
	}

	return resp.Data, nil
}

// Update is an update.
type Update struct {
	Method      string `json:"method"`
	EntityType  string `json:"entityType"`
	EntityID    int    `json:"entityId"`
	Timestamp   int    `json:"timeStamp"`
	SeriesID    int    `json:"seriesId"`
	MergeToID   int    `json:"mergeToId"`
	MergeToType string `json:"mergeToType"`
}

// GetUpdates returns updates since a given time.
func (c *Client) GetUpdates(since time.Time) ([]Update, error) {
	params := url.Values{}
	params.Add("since", fmt.Sprintf("%d", since.Unix()))

	var resp struct {
		Data []Update `json:"data"`
	}

	if err := c.get("/updates", params, &resp); err != nil {
		return nil, err
	}

	return resp.Data, nil
}