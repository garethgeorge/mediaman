package thetvdb

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// This file is an LLM translation of https://raw.githubusercontent.com/thetvdb/tvdb-v4-python/refs/heads/main/tvdb_v4_official.py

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
	fmt.Printf("Request: %s\n", req.URL.String())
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

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}

// SearchResult represents a single search result.

// SearchResult represents a single item in the 'data' array.
// The fields are a union of all possible keys present in the example results (series, movie, list).
type SearchResult struct {
	ObjectID        string            `json:"objectID"`
	Aliases         []string          `json:"aliases,omitempty"`
	Country         string            `json:"country,omitempty"`
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	FirstAirTime    string            `json:"first_air_time,omitempty"`
	PrimaryLanguage string            `json:"primary_language,omitempty"`
	PrimaryType     string            `json:"primary_type"`
	Status          string            `json:"status,omitempty"`
	Type            string            `json:"type"`
	TVDBID          string            `json:"tvdb_id"`
	Year            string            `json:"year,omitempty"`
	Slug            string            `json:"slug,omitempty"`
	Director        string            `json:"director,omitempty"`
	ExtendedTitle   string            `json:"extended_title,omitempty"`
	Translations    map[string]string `json:"translations"`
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

// GetMovie returns a movie.
func (c *Client) GetMovie(id string) (any, error) {
	var resp struct {
		Data any `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/movies/%s", id), nil, &resp); err != nil {
		return nil, err
	}

	return resp.Data, nil
}

type Series struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	Slug             string   `json:"slug"`
	Image            string   `json:"image"`
	NameTranslations []string `json:"nameTranslations"`
	Aliases          []struct {
		Language string `json:"language"`
		Name     string `json:"name"`
	} `json:"aliases"`
	FirstAired        string `json:"firstAired"`
	LastAired         string `json:"lastAired"`
	NextAired         string `json:"nextAired"`
	Score             int    `json:"score"`
	OriginalCountry   string `json:"originalCountry"`
	OriginalLanguage  string `json:"originalLanguage"`
	DefaultSeasonType int    `json:"defaultSeasonType"`
	IsOrderRandomized bool   `json:"isOrderRandomized"`
	LastUpdated       string `json:"lastUpdated"`
	AverageRuntime    int    `json:"averageRuntime"`
	Year              string `json:"year"`

	Seasons []Season `json:"seasons"`
	Tags    []struct {
		ID      int    `json:"id"`
		Tag     int    `json:"tag"`
		TagName string `json:"tagName"`
		Name    string `json:"name"`
	} `json:"tags"`

	SeasonTypes []SeasonTypeInfo `json:"seasonTypes"`
}

type Episode struct {
	AbsoluteNumber       int      `json:"absoluteNumber"`
	Aired                string   `json:"aired,omitempty"`
	AirsAfterSeason      int      `json:"airsAfterSeason,omitempty"`
	AirsBeforeEpisode    int      `json:"airsBeforeEpisode,omitempty"`
	AirsBeforeSeason     int      `json:"airsBeforeSeason,omitempty"`
	FinaleType           string   `json:"finaleType,omitempty"`
	ID                   float64  `json:"id"`
	Image                string   `json:"image,omitempty"`
	ImageType            int      `json:"imageType,omitempty"`
	IsMovie              int      `json:"isMovie"`
	LastUpdated          string   `json:"lastUpdated"`
	Name                 string   `json:"name"`
	NameTranslations     []string `json:"nameTranslations"`
	Number               int      `json:"number"`
	Overview             string   `json:"overview,omitempty"`
	OverviewTranslations []string `json:"overviewTranslations"`
	Runtime              int      `json:"runtime"`
	SeasonNumber         int      `json:"seasonNumber"`
	SeriesID             int64    `json:"seriesId"`
	Year                 string   `json:"year"`
}

// Season represents a season of the series.
type Season struct {
	ID          int            `json:"id"`
	SeriesID    int            `json:"seriesId"`
	Type        SeasonTypeInfo `json:"type"`
	Number      int            `json:"number"`
	Image       string         `json:"image,omitempty"`
	ImageType   int            `json:"imageType,omitempty"`
	LastUpdated string         `json:"lastUpdated"`
}

// SeasonTypeInfo provides details about the season's numbering type.
type SeasonTypeInfo struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	AlternateName string `json:"alternateName"`
}

// GetSeriesExtended returns a series with extended information.
func (c *Client) GetSeriesExtended(id string) (*Series, error) {
	var resp struct {
		Data Series `json:"data"`
	}

	if err := c.get(fmt.Sprintf("/series/%s/extended", id), nil, &resp); err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

func (c *Client) GetMetadataAndEpisodes(seriesId string) (*Series, []Episode, error) {
	var resp struct {
		Data struct {
			Series   Series    `json:"series"`
			Episodes []Episode `json:"episodes"`
		} `json:"data"`
	}

	urlValues := url.Values{}
	urlValues.Add("page", fmt.Sprintf("%d"))
	url := fmt.Sprintf(
		"/series/%s/episodes/default",
		seriesId,
	) + "?" + urlValues.Encode()

	if err := c.get(url, urlValues, &resp); err != nil {
		return nil, nil, err
	}

	return &resp.Data.Series, resp.Data.Episodes, nil
}

func GetDefaultSeasonTypeForSeries(series *Series) string {
	idx := series.DefaultSeasonType - 1
	if idx > 0 && idx < len(series.SeasonTypes) {
		return series.SeasonTypes[idx].Type
	}
	return "default"
}
