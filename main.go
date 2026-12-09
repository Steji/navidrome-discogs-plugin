package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/navidrome/navidrome/plugins/pdk/go/host"
	"github.com/navidrome/navidrome/plugins/pdk/go/metadata"
)

//go:embed manifest.json
var manifestJSON []byte

const discogsSearchURL = "https://api.discogs.com/database/search"

var userAgent = "NavidromeDiscogsPlugin/" + pluginVersion() + " +https://github.com/steji/navidrome-discogs-plugin"

func pluginVersion() string {
	var m struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifestJSON, &m); err != nil || m.Version == "" {
		return "0.0.0"
	}
	return m.Version
}

type discogsSearchResponse struct {
	Results []discogsSearchResult `json:"results"`
}

type discogsSearchResult struct {
	CoverImage string `json:"cover_image"`
	Thumb      string `json:"thumb"`
}

type discogsPlugin struct{}

func (d *discogsPlugin) GetArtistImages(req metadata.ArtistRequest) (*metadata.ArtistImagesResponse, error) {
	artist := strings.TrimSpace(req.Name)
	if artist == "" {
		return &metadata.ArtistImagesResponse{}, nil
	}

	q := url.Values{}
	q.Set("type", "artist")
	q.Set("per_page", "5")
	q.Set("q", artist)

	results, err := searchDiscogs(q)
	if err != nil {
		return nil, err
	}

	imageURL := pickBestImageURL(results)
	if imageURL == "" {
		return &metadata.ArtistImagesResponse{}, nil
	}

	return &metadata.ArtistImagesResponse{
		Images: []metadata.ImageInfo{{URL: imageURL, Size: 600}},
	}, nil
}

func (d *discogsPlugin) GetAlbumImages(req metadata.AlbumRequest) (*metadata.AlbumImagesResponse, error) {
	album := strings.TrimSpace(req.Name)
	artist := strings.TrimSpace(req.Artist)
	if album == "" && artist == "" {
		return &metadata.AlbumImagesResponse{}, nil
	}

	q := url.Values{}
	q.Set("type", "master")
	q.Set("per_page", "5")
	if album != "" {
		q.Set("release_title", album)
	}
	if artist != "" {
		q.Set("artist", artist)
	}

	results, err := searchDiscogs(q)
	if err != nil {
		return nil, err
	}

	imageURL := pickBestImageURL(results)
	if imageURL == "" {
		q.Set("type", "release")
		results, err = searchDiscogs(q)
		if err != nil {
			return nil, err
		}
		imageURL = pickBestImageURL(results)
	}
	if imageURL == "" {
		return &metadata.AlbumImagesResponse{}, nil
	}

	return &metadata.AlbumImagesResponse{
		Images: []metadata.ImageInfo{{URL: imageURL, Size: 600}},
	}, nil
}

func searchDiscogs(q url.Values) ([]discogsSearchResult, error) {
	fullURL := discogsSearchURL + "?" + q.Encode()
	headers := map[string]string{
		"User-Agent": userAgent,
		"Accept":     "application/json",
	}
	if token, ok := host.ConfigGet("token"); ok && strings.TrimSpace(token) != "" {
		headers["Authorization"] = "Discogs token=" + strings.TrimSpace(token)
	}

	resp, err := host.HTTPSend(host.HTTPRequest{
		Method:    "GET",
		URL:       fullURL,
		Headers:   headers,
		TimeoutMs: 10000,
	})
	if err != nil {
		return nil, fmt.Errorf("discogs request failed: %w", err)
	}

	if resp.StatusCode == 429 {
		return nil, metadata.MetadataAgentErrorRetryLater
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("discogs returned HTTP %d", resp.StatusCode)
	}

	var parsed discogsSearchResponse
	if err := json.Unmarshal(resp.Body, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse discogs response: %w", err)
	}

	return parsed.Results, nil
}

func isUnwantedImageURL(raw string) bool {
	u := strings.ToLower(strings.TrimSpace(raw))
	if u == "" {
		return true
	}
	target := u
	if parsed, err := url.Parse(u); err == nil && parsed.Path != "" {
		// Check only the path so hostnames like i.discogs.com do not match "disc".
		target = parsed.Path
	}
	blocked := []string{
		"spacer.gif",
		"vinyl",
		"disc",
		"record",
		"label",
		"center",
		"matrix",
		"runout",
		"back",
	}
	for _, b := range blocked {
		if strings.Contains(target, b) {
			return true
		}
	}
	return false
}

func pickBestImageURL(results []discogsSearchResult) string {
	for _, r := range results {
		if !isUnwantedImageURL(r.CoverImage) {
			return strings.TrimSpace(r.CoverImage)
		}
	}
	for _, r := range results {
		if !isUnwantedImageURL(r.Thumb) {
			return strings.TrimSpace(r.Thumb)
		}
	}
	return ""
}

var (
	_ metadata.ArtistImagesProvider = (*discogsPlugin)(nil)
	_ metadata.AlbumImagesProvider  = (*discogsPlugin)(nil)
)

func init() {
	metadata.Register(&discogsPlugin{})
}

func main() {}
