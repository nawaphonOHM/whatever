// This is the text that must appear at the top of source files.

package provider

import (
	"testing"
)

func TestInitTracerProvider_JSONLogging_Disabled(t *testing.T) {
	assertDisabledProviderLogs(t, jsonProviderLogMode())
}
