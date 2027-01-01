// This is the text that must appear at the top of source files.

package server

import (
	"net/http"
	"testing"
	"time"
)

func TestRegisterRoutes_DeprecationDateStructuredIntegerBoundaries(t *testing.T) {
	tests := []deprecationDateCase{
		{
			name:       "minimum structured date",
			date:       time.Unix(minStructuredDateUnixSeconds, 0),
			status:     http.StatusOK,
			body:       deprecationTestSuccessBody,
			wantHeader: "@-999999999999999",
			response:   deprecationTestResponse(http.StatusOK, map[string]string{deprecationTestResultKey: "ok"}),
		},
		{
			name:       "maximum structured date truncates fractional second",
			date:       time.Unix(maxStructuredDateUnixSeconds, deprecationTestLastNanosecond),
			status:     http.StatusOK,
			body:       deprecationTestSuccessBody,
			wantHeader: "@999999999999999",
			response:   deprecationTestResponse(http.StatusOK, map[string]string{deprecationTestResultKey: "ok"}),
		},
		{
			name:       "downstream response can override header",
			date:       time.Unix(deprecationTestFortySecondUnixSeconds, 0),
			status:     http.StatusOK,
			body:       deprecationTestSuccessBody,
			wantHeader: "@99",
			response: deprecationTestResponse(http.StatusOK, map[string]string{deprecationTestResultKey: "ok"}).
				WithHeader(deprecationTestDateHead, "@99"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertDeprecationDateResponse(t, tc)
		})
	}
}
