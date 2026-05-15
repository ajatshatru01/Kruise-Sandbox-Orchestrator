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
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
)

// GenerateRandomString generates a random hex string of specified length.
func GenerateRandomString(length int) string {
	b := make([]byte, (length+1)/2)
	rand.Read(b) //nolint:errcheck
	return fmt.Sprintf("%x", b)[:length]
}

// GenerateSandboxID generates a unique sandbox ID.
func GenerateSandboxID() string {
	return GenerateRandomString(12)
}

// invalidDNSChars matches any character not allowed in a DNS label.
var invalidDNSChars = regexp.MustCompile(`[^a-z0-9-]`)

// SanitizeName sanitizes a name to be safe for use as a Kubernetes resource name:
//   - converts to lowercase
//   - replaces invalid characters with '-'
//   - trims leading/trailing '-'
//   - truncates to 63 characters (DNS label limit)
func SanitizeName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = invalidDNSChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 63 {
		s = s[:63]
	}
	return s
}

// MergeMaps merges multiple string maps into one. Later maps take precedence.
func MergeMaps(maps ...map[string]string) map[string]string {
	result := make(map[string]string)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

// ContainsString checks if a slice contains a string.
func ContainsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// RemoveString removes all occurrences of item from slice.
func RemoveString(slice []string, item string) []string {
	result := []string{}
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}

// GetStringMapValue safely gets a value from a map, returning defaultValue if absent.
func GetStringMapValue(m map[string]string, key, defaultValue string) string {
	if value, ok := m[key]; ok {
		return value
	}
	return defaultValue
}
