// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"

	"github.com/go-openapi/strfmt"
)

func TestDurationISO8601Value(t *testing.T) {
	assert.EqualT(t, strfmt.DurationISO8601(0), DurationISO8601Value(nil))

	const expected = 42
	duration := strfmt.DurationISO8601(expected)
	assert.EqualT(t, duration, DurationISO8601Value(&duration))
	assert.EqualValues(t, &duration, new(strfmt.Duration(expected)))
}
