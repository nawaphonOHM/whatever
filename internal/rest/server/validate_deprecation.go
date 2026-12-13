package server

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

const deprecationLinkURIReferenceCharacters = "abcdefghijklmnopqrstuvwxyz" +
	"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~!$&'()*+,;=:@/?#%[]"

// errInvalidDeprecationAt formats an invalid deprecation metadata error.
func errInvalidDeprecationAt(apiIdx int, prefix contracts.Pathz, reason string) error {
	return fmt.Errorf(
		"%w: API at index %d in prefix %q: %s",
		ErrInvalidDeprecation,
		apiIdx,
		prefix,
		reason,
	)
}

// isSafeDeprecationLink accepts URI-reference characters that are safe inside a Link target.
func isSafeDeprecationLink(link string) bool {
	return hasOnlyURIReferenceCharacters(link) && isValidURIReference(link)
}

func hasOnlyURIReferenceCharacters(link string) bool {
	for i := 0; i < len(link); i++ {
		if !strings.ContainsRune(deprecationLinkURIReferenceCharacters, rune(link[i])) {
			return false
		}
	}
	return true
}

func isValidURIReference(link string) bool {
	_, err := url.Parse(link)
	return err == nil
}

// isStructuredDateInRange reports whether a date fits RFC 9651's integer range.
func isStructuredDateInRange(date time.Time) bool {
	minimum := time.Unix(minStructuredDateUnixSeconds, 0)
	maximum := time.Unix(maxStructuredDateUnixSeconds, maxStructuredDateNanoseconds)
	return !date.Before(minimum) && !date.After(maximum)
}

// validateDeprecationMetadata checks the configured date and optional documentation link.
func validateDeprecationMetadata(
	api *contracts.ExportableAPI,
	apiIdx int,
	prefix contracts.Pathz,
) error {
	return firstValidationError(
		validateDeprecationDateFlag(api, apiIdx, prefix),
		validateDeprecationDateRange(api, apiIdx, prefix),
		validateDeprecationDocumentationLink(api, apiIdx, prefix),
	)
}

func validateDeprecationDateFlag(
	api *contracts.ExportableAPI,
	apiIdx int,
	prefix contracts.Pathz,
) error {
	if api.IsDeprecated != (api.DeprecationDate != nil) {
		return errInvalidDeprecationAt(
			apiIdx,
			prefix,
			"IsDeprecated and DeprecationDate must be configured together",
		)
	}
	return nil
}

func validateDeprecationDateRange(
	api *contracts.ExportableAPI,
	apiIdx int,
	prefix contracts.Pathz,
) error {
	if api.DeprecationDate != nil && !isStructuredDateInRange(*api.DeprecationDate) {
		return errInvalidDeprecationAt(apiIdx, prefix, "DeprecationDate is outside the structured date integer range")
	}
	return nil
}

func validateDeprecationDocumentationLink(
	api *contracts.ExportableAPI,
	apiIdx int,
	prefix contracts.Pathz,
) error {
	if api.DeprecationLink != "" && !isSafeDeprecationLink(api.DeprecationLink) {
		return errInvalidDeprecationAt(apiIdx, prefix, "DeprecationLink must be a safe URI reference")
	}
	return nil
}

func firstValidationError(validationErrors ...error) error {
	for _, err := range validationErrors {
		if err != nil {
			return err
		}
	}
	return nil
}

func snapshotDeprecationDate(date *time.Time) *time.Time {
	if date == nil {
		return nil
	}
	dateCopy := *date
	return &dateCopy
}
