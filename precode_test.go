package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMainHandlerWhenOK(t *testing.T) {
	count := 2
	city := "moscow"
	req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?count=%d&city=%s", count, city), nil) // здесь нужно создать запрос к сервису

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	assert.Equalf(t, responseRecorder.Code, http.StatusOK, "Got %v, expected %v", responseRecorder.Code, http.StatusOK)

	expectedData := strings.Join(cafeList[city][:count], ",")
	bodyData := responseRecorder.Body.String()
	assert.Equalf(t, bodyData, expectedData, "Got %v, expected %v", bodyData, expectedData)
}

func TestMainHandlerWithUnsupportedCity(t *testing.T) {
	count := 2
	city := "new-york"
	req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?count=%d&city=%s", count, city), nil) // здесь нужно создать запрос к сервису

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	assert.Equalf(t, responseRecorder.Code, http.StatusBadRequest, "Got %v, expected %v", responseRecorder.Code, http.StatusOK)

	expectedData := "wrong city"
	bodyData := responseRecorder.Body.String()
	assert.Equalf(t, bodyData, expectedData, "Got %v, expected %v", bodyData, expectedData)
}

func TestMainHandlerWhenCountMoreThanTotal(t *testing.T) {
	totalCount := 4
	city := "moscow"
	req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?count=%d&city=%s", totalCount+1, city), nil) // здесь нужно создать запрос к сервису

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	// здесь нужно добавить необходимые проверки
	assert.Equalf(t, responseRecorder.Code, http.StatusOK, "Got %v, expected %v", responseRecorder.Code, http.StatusOK)

	expectedData := strings.Join(cafeList[city], ",")
	bodyData := responseRecorder.Body.String()
	assert.Equalf(t, bodyData, expectedData, "Got %v, expected %v", bodyData, expectedData)
}
