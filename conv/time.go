// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import "github.com/go-openapi/strfmt"

// DateTime returns a pointer to of the [strfmt.DateTime] value passed in.
//
//go:fix inline
func DateTime(v strfmt.DateTime) *strfmt.DateTime {
	return new(v)
}

// DateTimeValue returns the value of the [strfmt.DateTime] pointer passed in or
// the default value if the pointer is nil.
func DateTimeValue(v *strfmt.DateTime) strfmt.DateTime {
	if v == nil {
		return strfmt.DateTime{}
	}

	return *v
}
