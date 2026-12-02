package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEscapeLike(t *testing.T) {
	got := escapeLike(`100%_complete\`)
	want := `100\%\_complete\\`
	if got != want {
		t.Fatalf("escapeLike() = %q, want %q", got, want)
	}
}

func TestInvalidMovieRequests(t *testing.T) {
	handler := New(nil, nil)
	tests := []struct {
		name string
		path string
	}{
		{name: "invalid movie id", path: "/api/v1/movies/not-a-number"},
		{name: "out-of-range recommendation limit", path: "/api/v1/recommendations?limit=21"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}
}
