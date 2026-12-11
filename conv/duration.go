// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import "github.com/go-openapi/strfmt"

// Duration returns a pointer to of the [strfmt.Duration] value passed in.
//
//go:fix inline
func Duration(v strfmt.Duration) *strfmt.Duration {
	return new(v)
}

// DurationValue returns the value of the [strfmt.Duration] pointer passed in or
// the default value if the pointer is nil.
func DurationValue(v *strfmt.Duration) strfmt.Duration {
	if v == nil {
		return strfmt.Duration(0)
	}

	return *v
}
