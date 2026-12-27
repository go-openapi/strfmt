// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import "github.com/go-openapi/strfmt"

// BigInt returns a pointer to the [strfmt.BigInt] value passed in.
//
//go:fix inline
func BigInt(v strfmt.BigInt) *strfmt.BigInt {
	return new(v)
}

// BigIntValue returns the value of the [strfmt.BigInt] pointer passed in or
// the default value if the pointer is nil.
func BigIntValue(v *strfmt.BigInt) strfmt.BigInt {
	if v == nil {
		return strfmt.BigInt{}
	}

	return *v
}
