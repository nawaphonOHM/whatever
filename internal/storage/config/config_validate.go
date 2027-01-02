package config

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrBucketNameInvalidCharacters identifies forbidden bucket-name characters.
	ErrBucketNameInvalidCharacters = errors.New("bucket name contains invalid characters")
	// ErrBucketNameLength identifies a bucket name outside the supported length range.
	ErrBucketNameLength = errors.New("bucket name length must be between")
	// ErrStorageBucketEmpty identifies an empty bucket name.
	ErrStorageBucketEmpty = errors.New("storage bucket cannot be empty")
	// ErrStorageSecretAccessKeyMissing identifies a missing secret access key.
	ErrStorageSecretAccessKeyMissing = errors.New(
		"storage secret access key cannot be empty when access key id is provided",
	)
	// ErrStorageAccessKeyIDMissing identifies a missing access key ID.
	ErrStorageAccessKeyIDMissing = errors.New(
		"storage access key id cannot be empty when secret access key is provided",
	)
)

// validateBucketNameChars verifies bucket name does not contain forbidden characters.
func validateBucketNameChars(bucket string) error {
	if strings.ContainsAny(bucket, " \t\r\n/\\") {
		return fmt.Errorf("%w: %q", ErrBucketNameInvalidCharacters, bucket)
	}

	return nil
}

// validateBucketLength verifies bucket name length is within limits.
func validateBucketLength(bucket string) error {
	if len(bucket) < MinBucketLength || len(bucket) > MaxBucketLength {
		return fmt.Errorf(
			"%w %d and %d characters: %q",
			ErrBucketNameLength,
			MinBucketLength,
			MaxBucketLength,
			bucket,
		)
	}

	return nil
}

// validateBucket checks bucket name presence, length, and valid characters.
func (c *Config) validateBucket() error {
	if c.Bucket == "" {
		return ErrStorageBucketEmpty
	}

	err := validateBucketLength(c.Bucket)
	if err != nil {
		return err
	}

	return validateBucketNameChars(c.Bucket)
}

// credentialMismatchError generates an error when only one credential field is set.
func (c *Config) credentialMismatchError() error {
	if c.AccessKeyID != "" {
		return ErrStorageSecretAccessKeyMissing
	}

	return ErrStorageAccessKeyIDMissing
}

// validateCredentials checks that AccessKeyID and SecretAccessKey are provided as a consistent pair.
func (c *Config) validateCredentials() error {
	hasKey := c.AccessKeyID != ""
	hasSecret := c.SecretAccessKey != ""
	if hasKey != hasSecret {
		return c.credentialMismatchError()
	}

	return nil
}

// validateIdentity checks bucket and credentials settings.
func (c *Config) validateIdentity() error {
	err := c.validateBucket()
	if err != nil {
		return err
	}

	return c.validateCredentials()
}

// Validate checks that the configuration values are valid.
func (c *Config) Validate() error {
	if c == nil {
		return ErrNilConfig
	}

	err := c.validateIdentity()
	if err != nil {
		return err
	}

	return c.validateSettings()
}
