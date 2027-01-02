package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

const (
	testKey          = "key"
	testValue        = "value"
	testDefault      = "default"
	testStatus       = 200
	testBadStatus    = 400
	testAccepted     = 202
	testUnauthorized = 401
	testAgeAlice     = 30
	testAgeBob       = 22
	testAgeCara      = 35
	testIntValue     = 42
	testInt64Value   = 999
	testUintValue    = 12
	testUint64Value  = 888
	testFloatValue   = 3.14
)

func newTestContext(t *testing.T) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	requestContext, _ := gin.CreateTestContext(w)
	requestContext.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	return requestContext, w
}

func TestContext_HeadersAndCookies(t *testing.T) {
	router := gin.New()
	router.GET("/headers", func(gc *gin.Context) {
		requestContext := newContext(gc)
		assert.Equal(t, "Bearer xyz", requestContext.GetHeader("Authorization"))
		cookie, err := requestContext.Cookie("session")
		assert.NoError(t, err)
		assert.Equal(t, "session-val", cookie)
		requestContext.Header("X-Custom", testValue)
		requestContext.SetHeader("X-Alias", testValue)
		requestContext.SetCookie(&http.Cookie{
			Name:     "remember",
			Value:    testValue,
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})
		requestContext.Status(testAccepted)
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/headers", nil)
	req.Header.Set("Authorization", "Bearer xyz")
	req.AddCookie(&http.Cookie{
		Name:     "session",
		Value:    "session-val",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, testAccepted, w.Code)
	assert.Equal(t, testValue, w.Header().Get("X-Custom"))
	assert.Contains(t, w.Header().Get("Set-Cookie"), "remember=value")
}

func TestContext_ParamsQueriesAndForms(t *testing.T) {
	router := gin.New()
	router.POST("/users/:id", func(gc *gin.Context) {
		requestContext := newContext(gc)
		assert.Equal(t, "42", requestContext.Param("id"))
		assert.Equal(t, "asc", requestContext.Query("sort"))
		assert.Equal(t, testDefault, requestContext.DefaultQuery("missing", testDefault))
		assert.Equal(t, []string{"1", "2"}, requestContext.QueryArray("filter"))
		assert.Equal(t, map[string]string{"a": "1"}, requestContext.QueryMap("tags"))
		assert.Equal(t, "formVal", requestContext.PostForm("field"))
		assert.Equal(t, []string{"x", "y"}, requestContext.PostFormArray("items"))
		props := map[string]string{testKey: testValue}
		assert.Equal(t, props, requestContext.PostFormMap("props"))
		gc.Status(testStatus)
	})
	path := "/users/42?sort=asc&filter=1&filter=2&tags[a]=1"
	body := "field=formVal&items=x&items=y&props[key]=value"
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, testStatus, w.Code)
}

func TestContext_DefaultForms(t *testing.T) {
	gc, _ := newTestContext(t)
	requestContext := newContext(gc)
	assert.Equal(t, testDefault, requestContext.DefaultPostForm(testKey, testDefault))
	assert.Empty(t, requestContext.PostForm(testKey))
	assert.Nil(t, requestContext.PostFormArray(testKey))
	assert.Empty(t, requestContext.PostFormMap(testKey))
}
