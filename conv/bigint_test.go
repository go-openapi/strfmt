// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import (
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestBigIntValue(t *testing.T) {
	assert.Equal(t, strfmt.BigInt{}, BigIntValue(nil))

	value, err := strfmt.ParseBigInt("123456789012345678901234567890")
	require.NoError(t, err)
	assert.Equal(t, value, BigIntValue(BigInt(value)))
}
