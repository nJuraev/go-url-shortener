package redirect_test

import (
	"errors"
	"net/http/httptest"
	"testing"
	"url-shortener/internal/http-server/handlers/url/redirect"
	"url-shortener/internal/http-server/handlers/url/redirect/mocks"
	"url-shortener/internal/lib/api"
	"url-shortener/internal/lib/logger/handlers/slogdiscard"
	"url-shortener/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedirectHandler(t *testing.T) {
	cases := []struct {
		name      string
		alias     string
		url       string
		respError string
		mockError error
	}{
		{
			name:  "Success",
			alias: "test_alias",
			url:   "https://google.com",
		},
		{
			name:      "Alias Not Found",
			alias:     "unknown_alias",
			url:       "",
			respError: "url not found",
			mockError: storage.ErrURLNotFound,
		},
		{
			name:      "Empty Alias",
			alias:     "",
			url:       "",
			respError: "invalid request",
			mockError: nil,
		},
		{
			name:      "Internal Error",
			alias:     "test_alias",
			url:       "",
			respError: "internal error",
			mockError: errors.New("internal error"),
		},
	}
	for _, tr := range cases {
		t.Run(tr.name, func(t *testing.T) {
			urlGetterMock := mocks.NewURLGetter(t)

			if tr.respError == "" || tr.mockError != nil {
				urlGetterMock.On("GetURL", tr.alias).Return(tr.url, tr.mockError).Once()
			}

			r := chi.NewRouter()

			r.Get("/{alias}", redirect.New(slogdiscard.NewDiscardLogger(), urlGetterMock))
			ts := httptest.NewServer(r)
			defer ts.Close()

			redirectToUrl, err := api.GetRedirect(ts.URL + "/" + tr.alias)
			require.NoError(t, err)

			assert.Equal(t, tr.url, redirectToUrl)
		})
	}
}
