package main

import (
	"errors"
	"testing"

	"github.com/navidrome/navidrome/plugins/pdk/go/host"
	"github.com/navidrome/navidrome/plugins/pdk/go/metadata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func resetMocks() {
	host.HTTPMock.ExpectedCalls = nil
	host.HTTPMock.Calls = nil
	host.ConfigMock.ExpectedCalls = nil
	host.ConfigMock.Calls = nil
}

func TestIsUnwantedImageURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{name: "empty string", url: "", want: true},
		{name: "whitespace only", url: "   ", want: true},
		{name: "spacer gif", url: "https://s.discogs.com/images/spacer.gif", want: true},
		{name: "vinyl keyword", url: "https://i.discogs.com/vinyl-photo.jpg", want: true},
		{name: "disc keyword uppercase", url: "https://i.discogs.com/DISC-01.jpg", want: true},
		{name: "back cover", url: "https://i.discogs.com/album-back.jpg", want: true},
		{name: "valid cover image", url: "https://i.discogs.com/abc123/cover.jpeg", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isUnwantedImageURL(tt.url))
		})
	}
}

func TestPickBestImageURL(t *testing.T) {
	t.Run("prefers valid cover image over thumb", func(t *testing.T) {
		results := []discogsSearchResult{
			{CoverImage: "https://s.discogs.com/spacer.gif", Thumb: "https://i.discogs.com/thumb1.jpg"},
			{CoverImage: "https://i.discogs.com/cover2.jpg", Thumb: "https://i.discogs.com/thumb2.jpg"},
		}
		assert.Equal(t, "https://i.discogs.com/cover2.jpg", pickBestImageURL(results))
	})

	t.Run("falls back to thumb when no valid cover image", func(t *testing.T) {
		results := []discogsSearchResult{
			{CoverImage: "https://i.discogs.com/vinyl.jpg", Thumb: "https://i.discogs.com/thumb1.jpg"},
		}
		assert.Equal(t, "https://i.discogs.com/thumb1.jpg", pickBestImageURL(results))
	})

	t.Run("returns empty when all images filtered or missing", func(t *testing.T) {
		results := []discogsSearchResult{
			{CoverImage: "https://s.discogs.com/spacer.gif", Thumb: "https://i.discogs.com/back.jpg"},
		}
		assert.Equal(t, "", pickBestImageURL(results))
	})
}

func TestGetAlbumImages(t *testing.T) {
	agent := &discogsPlugin{}

	t.Run("empty request returns empty response without HTTP call", func(t *testing.T) {
		resetMocks()
		resp, err := agent.GetAlbumImages(metadata.AlbumRequest{})
		require.NoError(t, err)
		assert.Empty(t, resp.Images)
	})

	t.Run("returns cover image and sends auth token when configured", func(t *testing.T) {
		resetMocks()
		host.ConfigMock.On("Get", "token").Return("secret-token", true).Once()
		host.HTTPMock.On("Send", mock.MatchedBy(func(req host.HTTPRequest) bool {
			return req.Method == "GET" &&
				req.Headers["Authorization"] == "Discogs token=secret-token" &&
				req.Headers["User-Agent"] == userAgent
		})).Return(&host.HTTPResponse{
			StatusCode: 200,
			Body:       []byte(`{"results":[{"cover_image":"https://i.discogs.com/ok-computer.jpg"}]}`),
		}, nil).Once()

		resp, err := agent.GetAlbumImages(metadata.AlbumRequest{Name: "OK Computer", Artist: "Radiohead"})
		require.NoError(t, err)
		require.Len(t, resp.Images, 1)
		assert.Equal(t, "https://i.discogs.com/ok-computer.jpg", resp.Images[0].URL)
		assert.Equal(t, int32(600), resp.Images[0].Size)
		host.ConfigMock.AssertExpectations(t)
		host.HTTPMock.AssertExpectations(t)
	})

	t.Run("returns retry later error on HTTP 429", func(t *testing.T) {
		resetMocks()
		host.ConfigMock.On("Get", "token").Return("", false).Once()
		host.HTTPMock.On("Send", mock.Anything).Return(&host.HTTPResponse{
			StatusCode: 429,
		}, nil).Once()

		resp, err := agent.GetAlbumImages(metadata.AlbumRequest{Name: "Kid A", Artist: "Radiohead"})
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, metadata.MetadataAgentErrorRetryLater)
	})

	t.Run("propagates HTTP transport error", func(t *testing.T) {
		resetMocks()
		host.ConfigMock.On("Get", "token").Return("", false).Once()
		host.HTTPMock.On("Send", mock.Anything).Return(nil, errors.New("network timeout")).Once()

		resp, err := agent.GetAlbumImages(metadata.AlbumRequest{Name: "Amnesiac", Artist: "Radiohead"})
		assert.Nil(t, resp)
		assert.ErrorContains(t, err, "discogs request failed")
	})
}

func TestGetArtistImages(t *testing.T) {
	agent := &discogsPlugin{}

	t.Run("empty artist name returns empty response", func(t *testing.T) {
		resetMocks()
		resp, err := agent.GetArtistImages(metadata.ArtistRequest{Name: "  "})
		require.NoError(t, err)
		assert.Empty(t, resp.Images)
	})

	t.Run("returns artist image from Discogs", func(t *testing.T) {
		resetMocks()
		host.ConfigMock.On("Get", "token").Return("", false).Once()
		host.HTTPMock.On("Send", mock.MatchedBy(func(req host.HTTPRequest) bool {
			_, hasAuth := req.Headers["Authorization"]
			return !hasAuth && req.Method == "GET"
		})).Return(&host.HTTPResponse{
			StatusCode: 200,
			Body:       []byte(`{"results":[{"cover_image":"https://i.discogs.com/radiohead.jpg"}]}`),
		}, nil).Once()

		resp, err := agent.GetArtistImages(metadata.ArtistRequest{Name: "Radiohead"})
		require.NoError(t, err)
		require.Len(t, resp.Images, 1)
		assert.Equal(t, "https://i.discogs.com/radiohead.jpg", resp.Images[0].URL)
		host.HTTPMock.AssertExpectations(t)
	})
}
