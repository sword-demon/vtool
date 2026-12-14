package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouterUsesResolvedHandlerAndMiddleware(t *testing.T) {
	router, err := newRouter()
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/hello", nil)
	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "hello from ioc", recorder.Body.String())
	assert.Equal(t, "hello from ioc", recorder.Header().Get("X-Service"))
}
