/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package utils

import (
	"fmt"
)

// Error types for the sandbox orchestrator
type SandboxError struct {
	Code    string
	Message string
	Err     error
}

// Standard error codes
const (
	ErrorCodeInternalError    = "InternalError"
	ErrorCodeInvalidInput     = "InvalidInput"
	ErrorCodeNotFound         = "NotFound"
	ErrorCodeAlreadyExists    = "AlreadyExists"
	ErrorCodeUnauthorized     = "Unauthorized"
	ErrorCodeResourceQuota    = "ResourceQuotaExceeded"
	ErrorCodeTimeout          = "Timeout"
	ErrorCodeConcurrencyLimit = "ConcurrencyLimitExceeded"
)

// NewSandboxError creates a new SandboxError
func NewSandboxError(code, message string, err error) *SandboxError {
	return &SandboxError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Error implements the error interface
func (se *SandboxError) Error() string {
	if se.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", se.Code, se.Message, se.Err)
	}
	return fmt.Sprintf("[%s] %s", se.Code, se.Message)
}

// Unwrap returns the underlying error
func (se *SandboxError) Unwrap() error {
	return se.Err
}

// IsErrorCode checks if the error matches a specific code
func IsErrorCode(err error, code string) bool {
	if se, ok := err.(*SandboxError); ok {
		return se.Code == code
	}
	return false
}

// WrapError wraps an error with context
func WrapError(code, message string, err error) error {
	return NewSandboxError(code, message, err)
}
