// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import "github.com/go-openapi/strfmt"

// Date returns a pointer to of the [strfmt.Date] value passed in.
//
//go:fix inline
func Date(v strfmt.Date) *strfmt.Date {
	return new(v)
}

// DateValue returns the value of the [strfmt.Date] pointer passed in or
// the default value if the pointer is nil.
func DateValue(v *strfmt.Date) strfmt.Date {
	if v == nil {
		return strfmt.Date{}
	}

	return *v
}
