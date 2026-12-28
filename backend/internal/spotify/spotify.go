// Package spotify calls the parts of Spotify the jukebox needs.
package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	// ErrInvalidGrant means the code or refresh token no longer works; the host
	// has to connect again.
	ErrInvalidGrant = errors.New("spotify: invalid_grant")
	// ErrUnauthorized means the access token was refused.
	ErrUnauthorized = errors.New("spotify: access token refused")
	// ErrBusy means Spotify's rate limit was hit.
	ErrBusy = errors.New("spotify: rate limited")
	// ErrNoDevice means the player page is not known to Spotify (yet).
	ErrNoDevice = errors.New("spotify: device not found")
	// ErrRefused means Spotify forbids playback, usually without Premium.
	ErrRefused = errors.New("spotify: playback refused")
)

// Scopes cover search and playback, so the host connects only once (spec 6.2).
const Scopes = "user-read-playback-state user-modify-playback-state streaming user-read-email user-read-private"

// Client is one Spotify app.
type Client struct {
	ID          string
	Secret      string
	RedirectURI string
	AccountsURL string // empty means https://accounts.spotify.com
	APIURL      string // empty means https://api.spotify.com
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

func (c Client) accounts() string {
	if c.AccountsURL != "" {
		return c.AccountsURL
	}
	return "https://accounts.spotify.com"
}

func (c Client) api() string {
	if c.APIURL != "" {
		return c.APIURL
	}
	return "https://api.spotify.com"
}

// AuthorizeURL is where the host gives consent.
func (c Client) AuthorizeURL(state string) string {
	q := url.Values{
		"response_type": {"code"},
		"client_id":     {c.ID},
		"redirect_uri":  {c.RedirectURI},
		"scope":         {Scopes},
		"state":         {state},
	}
	return c.accounts() + "/authorize?" + q.Encode()
}

// Token is the answer of the token endpoint.
type Token struct {
	Access    string
	Refresh   string // empty when Spotify keeps the old one
	ExpiresIn time.Duration
}

// Exchange turns the code from the consent redirect into tokens.
func (c Client) Exchange(ctx context.Context, code string) (Token, error) {
	t, err := c.token(ctx, url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {c.RedirectURI},
	})
	if err == nil && t.Refresh == "" {
		err = errors.New("spotify: no refresh token in the answer")
	}
	return t, err
}

// Refresh gets a new access token.
func (c Client) Refresh(ctx context.Context, refreshToken string) (Token, error) {
	return c.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
}

func (c Client) token(ctx context.Context, form url.Values) (Token, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.accounts()+"/api/token", strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.ID, c.Secret)
	res, err := httpClient.Do(req)
	if err != nil {
		return Token{}, err
	}
	defer res.Body.Close()
	var body struct {
		Access    string `json:"access_token"`
		Refresh   string `json:"refresh_token"`
		ExpiresIn int    `json:"expires_in"`
		Error     string `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&body)
	switch {
	case body.Error == "invalid_grant":
		return Token{}, ErrInvalidGrant
	case res.StatusCode != http.StatusOK:
		return Token{}, fmt.Errorf("spotify: token endpoint answered %d %q", res.StatusCode, body.Error)
	case decodeErr != nil:
		return Token{}, fmt.Errorf("spotify: token answer: %w", decodeErr)
	case body.Access == "":
		return Token{}, errors.New("spotify: no access token in the answer")
	}
	return Token{body.Access, body.Refresh, time.Duration(body.ExpiresIn) * time.Second}, nil
}

// Track is a search result.
type Track struct {
	URI        string `json:"uri"`
	ISRC       string `json:"isrc,omitempty"`
	Title      string `json:"title"`
	Artists    string `json:"artists"`
	Album      string `json:"album"`
	ImageURL   string `json:"imageUrl,omitempty"`
	DurationMS int    `json:"durationMs"`
	URL        string `json:"url,omitempty"` // the track on Spotify, for attribution
}

// Search returns playable tracks in Vietnam, one per recording, best first.
func (c Client) Search(ctx context.Context, accessToken, query string) ([]Track, error) {
	// Development Mode returns at most 10 results.
	q := url.Values{"q": {query}, "type": {"track"}, "market": {"VN"}, "limit": {"10"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.api()+"/v1/search?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusTooManyRequests:
		return nil, ErrBusy
	default:
		return nil, fmt.Errorf("spotify: search answered %d", res.StatusCode)
	}

	var body struct {
		Tracks struct {
			Items []item `json:"items"`
		} `json:"tracks"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("spotify: search answer: %w", err)
	}
	return collapse(body.Tracks.Items), nil
}

// Play starts one track on a device. Playback stops when the track ends.
func (c Client) Play(ctx context.Context, accessToken, device, uri string, positionMS int64) error {
	body, err := json.Marshal(map[string]any{"uris": []string{uri}, "position_ms": positionMS})
	if err != nil {
		return err
	}
	return c.player(ctx, accessToken, "play", url.Values{"device_id": {device}}, string(body))
}

// RepeatOff stops the account's own repeat setting from looping a track.
func (c Client) RepeatOff(ctx context.Context, accessToken, device string) error {
	return c.player(ctx, accessToken, "repeat", url.Values{"device_id": {device}, "state": {"off"}}, "")
}

func (c Client) player(ctx context.Context, accessToken, action string, q url.Values, body string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut,
		c.api()+"/v1/me/player/"+action+"?"+q.Encode(), strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode < 300:
		return nil
	case res.StatusCode == http.StatusUnauthorized:
		return ErrUnauthorized
	case res.StatusCode == http.StatusForbidden:
		return ErrRefused
	case res.StatusCode == http.StatusNotFound:
		return ErrNoDevice
	case res.StatusCode == http.StatusTooManyRequests:
		return ErrBusy
	}
	return fmt.Errorf("spotify: %s answered %d", action, res.StatusCode)
}

type item struct {
	URI        string `json:"uri"`
	Name       string `json:"name"`
	DurationMS int    `json:"duration_ms"`
	IsPlayable *bool  `json:"is_playable"`
	Popularity int    `json:"popularity"` // may be absent in Development Mode
	Artists    []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Name   string `json:"name"`
		Images []struct {
			URL string `json:"url"`
		} `json:"images"` // largest first
	} `json:"album"`
	ExternalIDs struct {
		ISRC string `json:"isrc"`
	} `json:"external_ids"`
	ExternalURLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
}

// collapse keeps the most popular copy of each recording, at the place of the
// first one. Without popularity the first, most relevant, copy stays.
func collapse(items []item) []Track {
	tracks := []Track{}
	var popularity []int
	seen := map[string]int{}
	for _, it := range items {
		if it.URI == "" || it.DurationMS <= 0 || (it.IsPlayable != nil && !*it.IsPlayable) {
			continue
		}
		names := make([]string, len(it.Artists))
		for i, a := range it.Artists {
			names[i] = a.Name
		}
		t := Track{
			URI: it.URI, ISRC: it.ExternalIDs.ISRC, Title: it.Name, Artists: strings.Join(names, ", "),
			Album: it.Album.Name, DurationMS: it.DurationMS, URL: it.ExternalURLs.Spotify,
		}
		if n := len(it.Album.Images); n > 0 {
			// The smallest image at the end is 64px, too soft on sharp screens.
			t.ImageURL = it.Album.Images[n/2].URL
		}
		if at, ok := seen[t.ISRC]; ok && t.ISRC != "" {
			if it.Popularity > popularity[at] {
				tracks[at], popularity[at] = t, it.Popularity
			}
			continue
		}
		seen[t.ISRC] = len(tracks)
		tracks = append(tracks, t)
		popularity = append(popularity, it.Popularity)
	}
	return tracks
}
