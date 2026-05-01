package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	moscow := cafeList["moscow"]
	tula := cafeList["tula"]

	requests := map[string][]struct {
		count, want int
	}{
		"moscow": {
			{0, 1},
			{1, 1},
			{2, 2},
			{100, len(moscow)},
		},
		"tula": {
			{0, 1},
			{1, 1},
			{2, 2},
			{100, len(tula)},
		},
	}

	for city, cases := range requests {
		for _, v := range cases {
			response := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/cafe", nil)

			query := req.URL.Query()
			query.Set("city", city)
			query.Set("count", strconv.Itoa(v.count))
			req.URL.RawQuery = query.Encode()

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			body := response.Body.String()
			elems := strings.Split(body, ",")

			assert.Equal(t, v.want, len(elems))
			if v.count == 0 {
				assert.Empty(t, body)
			}
		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/cafe", nil)

		query := req.URL.Query()
		query.Set("city", "moscow")
		query.Set("search", v.search)
		req.URL.RawQuery = query.Encode()

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()

		if v.wantCount == 0 {
			assert.Empty(t, body)
			continue
		}

		elems := strings.Split(body, ",")

		for _, e := range elems {
			assert.True(t, strings.Contains(strings.ToLower(e), strings.ToLower(v.search)))
		}
	}
}
