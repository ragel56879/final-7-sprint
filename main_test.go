package main

import (
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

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
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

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

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(len(cafeList["moscow"]), 100)},
	}
	baseRequest := "/cafe?city=moscow&count="
	handler := http.HandlerFunc(mainHandle)

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", baseRequest+strconv.Itoa(v.count), nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		answer := strings.Split(response.Body.String(), ",")
		answerLen := len(answer)
		if answer[0] == "" {
			answerLen = 0
		}

		assert.Equal(t, v.want, answerLen)
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	baseRequest := "/cafe?city=moscow&search="

	handler := http.HandlerFunc(mainHandle)

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", baseRequest+v.search, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		for _, resp := range strings.Split(response.Body.String(), ",") {
			strings.TrimSpace(response.Body.String())
			if strings.Contains(strings.ToLower(resp), strings.ToLower(v.search)) {
				assert.Equal(t, v.wantCount, len(strings.Split(response.Body.String(), ",")))
			}
		}
	}
}
