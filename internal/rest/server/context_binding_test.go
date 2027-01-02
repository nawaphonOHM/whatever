package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bindingPayload struct {
	Name string `json:"name" form:"name" header:"Name" uri:"name"`
	Age  int    `json:"age" form:"age" uri:"age"`
}

func TestContext_BindJSON(t *testing.T) {
	router := gin.New()
	var payload bindingPayload
	router.POST("/json", func(gc *gin.Context) {
		require.NoError(t, newContext(gc).ShouldBindJSON(&payload))
		gc.Status(testStatus)
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/json",
		strings.NewReader(`{"name":"Alice","age":30}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, testStatus, w.Code)
	assert.Equal(t, "Alice", payload.Name)
	assert.Equal(t, testAgeAlice, payload.Age)
}

func TestContext_BindQuery(t *testing.T) {
	router := gin.New()
	var payload bindingPayload
	router.GET("/query", func(gc *gin.Context) {
		requestContext := newContext(gc)
		require.NoError(t, requestContext.ShouldBindQuery(&payload))
		require.NoError(t, requestContext.BindQuery(&payload))
		gc.Status(testStatus)
	})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		"/query?name=Bob&age=22", nil))
	assert.Equal(t, testStatus, w.Code)
	assert.Equal(t, "Bob", payload.Name)
	assert.Equal(t, testAgeBob, payload.Age)
}

func registerURIAndHeaderRoutes(
	t *testing.T,
	router *gin.Engine,
	uriPayload, headerPayload *bindingPayload,
) {
	t.Helper()
	router.GET("/uri/:name/:age", func(gc *gin.Context) {
		requestContext := newContext(gc)
		require.NoError(t, requestContext.ShouldBindURI(uriPayload))
		require.NoError(t, requestContext.BindURI(uriPayload))
		require.NoError(t, requestContext.ShouldBindHeader(headerPayload))
		require.NoError(t, requestContext.BindHeader(headerPayload))
		gc.Status(testStatus)
	})
}

func TestContext_BindURIAndHeader(t *testing.T) {
	router := gin.New()
	var uriPayload, headerPayload bindingPayload
	registerURIAndHeaderRoutes(t, router, &uriPayload, &headerPayload)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/uri/Cara/35", nil)
	req.Header.Set("Name", "Cara")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, "Cara", uriPayload.Name)
	assert.Equal(t, testAgeCara, uriPayload.Age)
	assert.Equal(t, "Cara", headerPayload.Name)
}
