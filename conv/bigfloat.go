// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import "github.com/go-openapi/strfmt"

// BigFloat returns a pointer to the [strfmt.BigFloat] value passed in.
//
//go:fix inline
func BigFloat(v strfmt.BigFloat) *strfmt.BigFloat {
	return new(v)
}

// BigFloatValue returns the value of the [strfmt.BigFloat] pointer passed in or
// the default value if the pointer is nil.
func BigFloatValue(v *strfmt.BigFloat) strfmt.BigFloat {
	if v == nil {
		return strfmt.BigFloat{}
	}

	return *v
}
