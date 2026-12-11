// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package strfmt

import (
	"encoding/json"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// rawOctets is not valid UTF-8, and holds a NUL.
const rawOctets = "\xff\x00a"

func TestFormatBinary(t *testing.T) {
	t.Run("should copy text unchanged", func(t *testing.T) {
		input := []byte(rawOctets)

		var b Binary
		require.NoError(t, b.UnmarshalText(input))
		assert.Equal(t, Binary(rawOctets), b)
		assert.EqualT(t, rawOctets, b.String())

		input[0] = 'x'
		assert.Equal(t, Binary(rawOctets), b, "UnmarshalText should copy its input")

		text, err := b.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, []byte(rawOctets), text)

		text[0] = 'x'
		assert.Equal(t, Binary(rawOctets), b, "MarshalText should return a copy")
	})

	t.Run("should not decode base64", func(t *testing.T) {
		const b64 = "aGVsbG8=" // "hello" in base64

		var b Binary
		require.NoError(t, b.UnmarshalText([]byte(b64)))
		assert.EqualT(t, b64, b.String())
	})

	t.Run("should be registered as the binary format", func(t *testing.T) {
		assert.TrueT(t, Default.ContainsName("binary"))
		assert.TrueT(t, Default.Validates("binary", rawOctets))
		assert.TrueT(t, Default.Validates("binary", ""))

		value, err := Default.Parse("binary", rawOctets)
		require.NoError(t, err)
		parsed, ok := value.(*Binary)
		require.TrueT(t, ok, "Parse should return a *Binary")
		assert.Equal(t, Binary(rawOctets), *parsed)
	})

	t.Run("should escape for a URL path segment", func(t *testing.T) {
		b := Binary("a/b c+\xff\x00")
		escaped := b.PathEscape()
		assert.EqualT(t, "a%2Fb%20c+%FF%00", escaped)

		var back Binary
		require.NoError(t, back.UnescapePath(escaped))
		assert.Equal(t, b, back)
	})

	t.Run("should escape for a URL query or form value", func(t *testing.T) {
		b := Binary("a/b c+\xff\x00&=")
		escaped := b.QueryEscape()
		assert.EqualT(t, "a%2Fb+c%2B%FF%00%26%3D", escaped)

		var back Binary
		require.NoError(t, back.UnescapeQuery(escaped))
		assert.Equal(t, b, back)
	})

	t.Run("should decode '+' differently in a path and a query", func(t *testing.T) {
		var path, query Binary
		require.NoError(t, path.UnescapePath("a+b"))
		require.NoError(t, query.UnescapeQuery("a+b"))
		assert.EqualT(t, "a+b", path.String())
		assert.EqualT(t, "a b", query.String())
	})

	t.Run("should reject a malformed escape and keep the value", func(t *testing.T) {
		b := Binary("keep")
		require.ErrorIs(t, b.UnescapePath("%zz"), ErrFormat)
		require.ErrorIs(t, b.UnescapeQuery("%2"), ErrFormat)
		assert.EqualT(t, "keep", b.String())
	})

	t.Run("should marshal valid UTF-8 as a JSON string", func(t *testing.T) {
		b := Binary("héllo \"x\"")

		data, err := json.Marshal(b)
		require.NoError(t, err)
		assert.JSONEqT(t, `"héllo \"x\""`, string(data))

		var back Binary
		require.NoError(t, json.Unmarshal(data, &back))
		assert.Equal(t, b, back)
	})

	t.Run("should refuse to marshal invalid UTF-8 as JSON", func(t *testing.T) {
		_, err := json.Marshal(Binary(rawOctets))
		require.Error(t, err)
		require.ErrorIs(t, err, ErrFormat)
		assert.StringContainsT(t, err.Error(), "byte format")

		_, err = json.Marshal(struct {
			B Binary `json:"b"`
		}{B: Binary(rawOctets)})
		require.Error(t, err, "the error should surface from a struct field too")
	})

	t.Run("should reject a JSON value that is not a string", func(t *testing.T) {
		var b Binary
		require.Error(t, json.Unmarshal([]byte(`12`), &b))
	})

	t.Run("should scan and return database values unchanged", func(t *testing.T) {
		var fromBytes Binary
		input := []byte(rawOctets)
		require.NoError(t, fromBytes.Scan(input))
		input[0] = 'x'
		assert.Equal(t, Binary(rawOctets), fromBytes, "Scan should copy its input")

		var fromString Binary
		require.NoError(t, fromString.Scan(rawOctets))
		assert.Equal(t, Binary(rawOctets), fromString)

		require.Error(t, fromString.Scan(123))

		value, err := fromString.Value()
		require.NoError(t, err)
		asBytes, ok := value.([]byte)
		require.TrueT(t, ok, "Value should return a []byte")
		assert.Equal(t, []byte(rawOctets), asBytes)
	})

	t.Run("should deep copy", func(t *testing.T) {
		b := Binary(rawOctets)
		out := b.DeepCopy()
		require.NotNil(t, out)
		assert.Equal(t, b, *out)

		(*out)[0] = 'x'
		assert.Equal(t, Binary(rawOctets), b, "DeepCopy should not share the octets")

		var nilBinary *Binary
		assert.Nil(t, nilBinary.DeepCopy())
	})
}
