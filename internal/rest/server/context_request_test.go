package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type testCtxKey string

const (
	ctxKeyA testCtxKey = "keyA"
	ctxKeyB testCtxKey = "keyB"
	ctxValA            = "valA"
	ctxValB            = "valB"
)

func makeContextReq(t *testing.T, method, path string, key testCtxKey, val string) *http.Request {
	ctx := context.WithValue(t.Context(), key, val)
	return httptest.NewRequestWithContext(ctx, method, path, nil)
}

func TestContext_SetRequestSync(t *testing.T) {
	gc, _ := gin.CreateTestContext(httptest.NewRecorder())
	gc.Request = makeContextReq(t, http.MethodGet, "/a", ctxKeyA, ctxValA)
	requestContext := newContext(gc)
	assert.Equal(t, ctxValA, requestContext.Context().Value(ctxKeyA))
	reqB := makeContextReq(t, http.MethodPost, "/b", ctxKeyB, ctxValB)
	requestContext.SetRequest(reqB)
	assert.Equal(t, ctxValB, requestContext.Context().Value(ctxKeyB))
	assert.Nil(t, requestContext.Context().Value(ctxKeyA))
	assert.Same(t, reqB, requestContext.ginCtx.Request)
	assert.Equal(t, ctxValB, requestContext.ginCtx.Request.Context().Value(ctxKeyB))
}

func TestContext_ContextValueAndCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), ctxKeyA, ctxValA))
	gc, _ := gin.CreateTestContext(httptest.NewRecorder())
	gc.Request = httptest.NewRequestWithContext(ctx, http.MethodGet, "/test", nil)
	requestContext := newContext(gc)
	assert.Equal(t, ctxValA, requestContext.Context().Value(ctxKeyA))
	cancel()
	assert.ErrorIs(t, requestContext.Context().Err(), context.Canceled)
}

func TestContext_Precedence(t *testing.T) {
	gc, _ := gin.CreateTestContext(httptest.NewRecorder())
	gc.Request = makeContextReq(t, http.MethodGet, "/g", ctxKeyA, ctxValA)
	requestContext := &Context{ginCtx: gc}
	assert.Equal(t, ctxValA, requestContext.Context().Value(ctxKeyA))
	requestContext.Request = makeContextReq(t, http.MethodGet, "/d", ctxKeyB, ctxValB)
	assert.Equal(t, ctxValB, requestContext.Context().Value(ctxKeyB))
	assert.Nil(t, requestContext.Context().Value(ctxKeyA))
}
