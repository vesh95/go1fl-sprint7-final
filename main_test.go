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

	requests := []struct {
		count, want int
		city        string
	}{
		{0, 0, "moscow"},
		{1, min(len(moscow), 1), "moscow"},
		{2, min(len(moscow), 2), "moscow"},
		{100, min(len(moscow), 100), "moscow"},
		{0, 0, "tula"},
		{1, min(len(tula), 1), "tula"},
		{2, min(len(tula), 2), "tula"},
		{100, min(len(tula), 100), "tula"},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/cafe", nil)

		query := req.URL.Query()
		query.Set("city", v.city)
		query.Set("count", strconv.Itoa(v.count))
		req.URL.RawQuery = query.Encode()

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		elems := strings.Split(body, ",")

		if v.count == 0 {
			assert.Empty(t, body)
			continue
		}
		assert.Len(t, elems, v.want)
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

		assert.Len(t, elems, v.wantCount)

		for _, e := range elems {
			assert.Contains(t, strings.ToLower(e), strings.ToLower(v.search))
		}
	}
}
