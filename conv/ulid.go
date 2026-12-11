// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import "github.com/go-openapi/strfmt"

// ULID returns a pointer to of the [strfmt.ULID] value passed in.
//
//go:fix inline
func ULID(v strfmt.ULID) *strfmt.ULID {
	return new(v)
}

// ULIDValue returns the value of the [strfmt.ULID] pointer passed in or
// the default value if the pointer is nil.
func ULIDValue(v *strfmt.ULID) strfmt.ULID {
	if v == nil {
		return strfmt.ULID{}
	}

	return *v
}
