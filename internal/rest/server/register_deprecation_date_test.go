// This is the text that must appear at the top of source files.

package server

import (
	"net/http"
	"testing"
	"time"
)

func TestRegisterRoutes_DeprecationDateHeader(t *testing.T) {
	tests := []deprecationDateCase{
		{
			name:       "past date",
			date:       time.Unix(deprecationTestPastUnixSeconds, 0),
			status:     http.StatusOK,
			body:       deprecationTestSuccessBody,
			wantHeader: "@1700000000",
			response:   deprecationTestResponse(http.StatusOK, map[string]string{deprecationTestResultKey: "ok"}),
		},
		{
			name:       "future date",
			date:       time.Unix(deprecationTestFutureUnixSeconds, 0),
			status:     http.StatusInternalServerError,
			body:       `{"error":"failed"}`,
			wantHeader: "@2500000000",
			response:   deprecationTestResponse(http.StatusInternalServerError, map[string]string{"error": "failed"}),
		},
		{
			name:       "epoch",
			date:       time.Unix(0, 0),
			status:     http.StatusNoContent,
			body:       "",
			wantHeader: "@0",
			response:   testNoContent(),
		},
		{
			name:       "negative fractional date truncates to Unix second",
			date:       time.Unix(-1, deprecationTestFractionalSecond),
			status:     http.StatusOK,
			body:       deprecationTestSuccessBody,
			wantHeader: "@-1",
			response:   deprecationTestResponse(http.StatusOK, map[string]string{deprecationTestResultKey: "ok"}),
		},
		{
			name:       "positive fractional date truncates to Unix second",
			date:       time.Unix(1, deprecationTestFractionalSecond),
			status:     http.StatusOK,
			body:       deprecationTestSuccessBody,
			wantHeader: "@1",
			response:   deprecationTestResponse(http.StatusOK, map[string]string{deprecationTestResultKey: "ok"}),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertDeprecationDateResponse(t, tc)
		})
	}
}
