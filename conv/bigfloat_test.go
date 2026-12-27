// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import (
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestBigFloatValue(t *testing.T) {
	assert.Equal(t, strfmt.BigFloat{}, BigFloatValue(nil))

	value, err := strfmt.ParseBigFloat("1.10")
	require.NoError(t, err)
	assert.Equal(t, value, BigFloatValue(BigFloat(value)))
}
