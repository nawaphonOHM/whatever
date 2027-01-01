// This is the text that must appear at the top of source files.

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

const (
	// testKey is a shared key for form and context state fixtures.
	testKey = "key"
	// testValue is a shared value for header, cookie and state fixtures.
	testValue = "value"
	// testDefault is the fallback used in query and form tests.
	testDefault = "default"
	// testStatus is the successful status used by context tests.
	testStatus = 200
	// testBadStatus is the bad-request status used by response tests.
	testBadStatus = 400
	// testAccepted is the accepted status used by response tests.
	testAccepted = 202
	// testUnauthorized is the unauthorized status used by response tests.
	testUnauthorized = 401
	// testAgeAlice is the age in the JSON binding fixture.
	testAgeAlice = 30
	// testAgeBob is the age in the query binding fixture.
	testAgeBob = 22
	// testAgeCara is the age in the URI binding fixture.
	testAgeCara = 35
	// testIntValue is the integer stored in the context state fixture.
	testIntValue = 42
	// testInt64Value is the signed 64-bit context state fixture.
	testInt64Value = 999
	// testUintValue is the unsigned integer context state fixture.
	testUintValue = 12
	// testUint64Value is the unsigned 64-bit context state fixture.
	testUint64Value = 888
	// testFloatValue is the floating-point context state fixture.
	testFloatValue = 3.14
)

func TestContext_HeadersAndCookies(t *testing.T) {
	r := gin.New()
	r.GET("/headers", func(gc *gin.Context) {
		c := newContext(gc)
		assert.Equal(t, "Bearer xyz", c.GetHeader("Authorization"))

		cookie, err := c.Cookie("session")
		require.NoError(t, err)
		assert.Equal(t, "session-val", cookie)
		c.Header("X-Custom", testValue)
		c.SetHeader("X-Alias", testValue)
		c.SetCookie(&http.Cookie{Name: "remember", Value: testValue})
		c.Status(testAccepted)
	})

	req := newBackgroundTestRequest(http.MethodGet, "/headers", nil)
	req.Header.Set("Authorization", "Bearer xyz")
	req.AddCookie(&http.Cookie{Name: "session", Value: "session-val"})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, testAccepted, w.Code)
	assert.Equal(t, testValue, w.Header().Get("X-Custom"))
	assert.Contains(t, w.Header().Get("Set-Cookie"), "remember=value")
}

func TestContext_ParamsQueriesAndForms(t *testing.T) {
	r := gin.New()
	r.POST("/users/:id", func(gc *gin.Context) {
		c := newContext(gc)
		assert.Equal(t, "42", c.Param("id"))
		assert.Equal(t, "asc", c.Query("sort"))
		assert.Equal(t, testDefault, c.DefaultQuery("missing", testDefault))
		assert.Equal(t, []string{"1", "2"}, c.QueryArray("filter"))
		assert.Equal(t, map[string]string{"a": "1"}, c.QueryMap("tags"))
		assert.Equal(t, "formVal", c.PostForm("field"))
		assert.Equal(t, []string{"x", "y"}, c.PostFormArray("items"))

		props := map[string]string{testKey: testValue}
		assert.Equal(t, props, c.PostFormMap("props"))
		gc.Status(testStatus)
	})

	path := "/users/42?sort=asc&filter=1&filter=2&tags[a]=1"
	body := "field=formVal&items=x&items=y&props[key]=value"
	req := newBackgroundTestRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, testStatus, w.Code)
}

func TestContext_DefaultForms(t *testing.T) {
	gc, _ := newTestContext()
	c := newContext(gc)
	assert.Equal(t, testDefault, c.DefaultPostForm(testKey, testDefault))
	assert.Empty(t, c.PostForm(testKey))
	assert.Nil(t, c.PostFormArray(testKey))
	assert.Empty(t, c.PostFormMap(testKey))
}

// newTestContext creates a Gin context with a request and response recorder.
func newTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = newBackgroundTestRequest(http.MethodGet, "/", nil)

	return c, w
}
