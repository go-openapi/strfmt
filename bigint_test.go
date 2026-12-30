// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package strfmt

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"math/big"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const (
	testBigInt   = "123456789012345678901234567890"
	testBigFloat = "-0.1234567890123456789012345678901234567890123456789"
)

func mustBigInt(t *testing.T, str string) BigInt {
	t.Helper()
	b, err := ParseBigInt(str)
	require.NoError(t, err)

	return b
}

func TestParseBigInt(t *testing.T) {
	for _, valid := range []string{"0", "7", "-7", testBigInt, "-" + testBigInt, strings.Repeat("9", maxNumberLength)} {
		assert.TrueT(t, IsBigInt(valid))
		assert.EqualT(t, valid, mustBigInt(t, valid).String())
	}

	for integer, want := range map[string]string{
		"1.0": "1", "1e3": "1000", "1E+3": "1000", "-1.50e1": "-15", "1200e-2": "12", "0.0012e4": "12",
		"0e99999999999999999999": "0", "-0.0": "0", "1e99999": "1" + strings.Repeat("0", 99_999),
	} {
		assert.TrueTf(t, IsBigInt(integer), "%s", integer)
		assert.EqualTf(t, want, mustBigInt(t, integer).String(), "%s", integer)
	}

	for _, invalid := range []string{
		"", " 1", "1 ", "+1", "01", "1.5", "1e-1", "15e-1", "0x10", "1_000", "nope", `"1"`, "null", "[1]", strings.Repeat("9", maxNumberLength+1),
		"1e100000", "1e9999999999", "1e99999999999999999999", "1.", "1e",
	} {
		assert.FalseT(t, IsBigInt(invalid))
		_, err := ParseBigInt(invalid)
		require.ErrorIs(t, err, ErrFormat)
		assert.LessT(t, len(err.Error()), 200)
	}
}

func TestBigInt_JSON(t *testing.T) {
	var got struct {
		A BigInt  `json:"a"`
		B *BigInt `json:"b"`
		C *BigInt `json:"c"`
	}
	const want = `{"a":` + testBigInt + `,"b":0,"c":null}`
	require.NoError(t, json.Unmarshal([]byte(want), &got))
	data, err := json.Marshal(got)
	require.NoError(t, err)
	assert.EqualT(t, want, string(data))

	for _, invalid := range []string{`{"a":"12"}`, `{"a":1.5}`, `{"a":1e-3}`, `{"a":true}`} {
		require.Errorf(t, json.Unmarshal([]byte(invalid), &got), "%s", invalid)
	}
}

func TestBigInt_Immutable(t *testing.T) {
	source := big.NewInt(12)
	b := NewBigInt(source)
	source.SetInt64(13)
	assert.EqualT(t, "12", b.String())

	b.Int().SetInt64(14)
	assert.EqualT(t, "12", b.String())

	other := b
	require.NoError(t, other.UnmarshalText([]byte("15")))
	assert.EqualT(t, "12", b.String())

	clone := b.DeepCopy()
	assert.TrueT(t, clone.Equal(b))
	assert.Nil(t, (*BigInt)(nil).DeepCopy())
}

func TestBigInt_Cmp(t *testing.T) {
	low, high := mustBigInt(t, testBigInt), mustBigInt(t, testBigInt[:len(testBigInt)-1]+"1")
	assert.EqualT(t, -1, low.Cmp(high))
	assert.EqualT(t, 1, high.Cmp(low))
	assert.EqualT(t, 1, low.Cmp(BigInt{}))
	assert.EqualT(t, -1, BigInt{}.Cmp(low))
	assert.TrueT(t, low.Equal(mustBigInt(t, testBigInt)))

	t.Run("0 is the zero value", func(t *testing.T) {
		for _, zero := range []BigInt{NewBigInt(nil), NewBigInt(new(big.Int)), mustBigInt(t, "0"), mustBigInt(t, "-0")} {
			assert.Equal(t, BigInt{}, zero)
			assert.EqualT(t, "0", zero.String())
			assert.EqualT(t, 0, zero.Int().Sign())
		}
	})
}

func TestBigInt_IsMultipleOf(t *testing.T) {
	huge := "1" + strings.Repeat("0", 40)
	for _, tc := range []struct {
		value, factor string
		want          bool
	}{
		{"10", "5", true},
		{"-10", "5", true},
		{"10", "-5", true},
		{"11", "5", false},
		{"0", "5", true},
		{"5", "0", false},
		{"0", "0", false},
		{"3", "6", false},
		{"-9223372036854775808", "-1", true},
		{"9007199254740993", "2", false}, // 2^53 + 1 is even as a float64
		{huge, "7", false},
		{huge, "1024", true},
		{"5", huge, false},
		{huge, huge, true},
	} {
		assert.EqualTf(t, tc.want, mustBigInt(t, tc.value).IsMultipleOf(mustBigInt(t, tc.factor)), "%s, %s", tc.value, tc.factor)
	}
}

func TestBigInt_Scan(t *testing.T) {
	for _, tc := range []struct {
		raw  any
		want string
	}{
		{nil, "0"}, {int64(-5), "-5"}, {testBigInt, testBigInt}, {[]byte(testBigInt), testBigInt},
	} {
		var b BigInt
		require.NoError(t, b.Scan(tc.raw))
		assert.EqualT(t, tc.want, b.String())

		value, err := b.Value()
		require.NoError(t, err)
		assert.Equal(t, tc.want, value)
	}

	b := mustBigInt(t, "3")
	for _, invalid := range []any{1.5, true, "1.5", []byte("x")} {
		require.ErrorIs(t, b.Scan(invalid), ErrFormat)
		assert.EqualT(t, "3", b.String())
	}
}

func TestBigNumbers_Encodings(t *testing.T) {
	bigInt, bigFloat := mustBigInt(t, testBigInt), mustBigFloat(t, testBigFloat)

	t.Run("gob", func(t *testing.T) {
		type pair struct {
			I BigInt
			F BigFloat
		}
		var buf bytes.Buffer
		var got pair
		require.NoError(t, gob.NewEncoder(&buf).Encode(pair{bigInt, bigFloat}))
		require.NoError(t, gob.NewDecoder(&buf).Decode(&got))
		assert.Equal(t, pair{bigInt, bigFloat}, got)
	})

	t.Run("binary", func(t *testing.T) {
		data, err := bigInt.MarshalBinary()
		require.NoError(t, err)
		var gotInt BigInt
		require.NoError(t, gotInt.UnmarshalBinary(data))
		assert.Equal(t, bigInt, gotInt)

		data, err = bigFloat.MarshalBinary()
		require.NoError(t, err)
		var gotFloat BigFloat
		require.NoError(t, gotFloat.UnmarshalBinary(data))
		assert.Equal(t, bigFloat, gotFloat)
	})

	t.Run("bson", func(t *testing.T) {
		data, err := bigInt.MarshalBSON()
		require.NoError(t, err)
		var gotInt BigInt
		require.NoError(t, gotInt.UnmarshalBSON(data))
		assert.Equal(t, bigInt, gotInt)

		data, err = bigFloat.MarshalBSON()
		require.NoError(t, err)
		var gotFloat BigFloat
		require.NoError(t, gotFloat.UnmarshalBSON(data))
		assert.Equal(t, bigFloat, gotFloat)

		data, err = Password("nope").MarshalBSON()
		require.NoError(t, err)
		require.ErrorIs(t, gotInt.UnmarshalBSON(data), ErrFormat)
		require.ErrorIs(t, gotFloat.UnmarshalBSON(data), ErrFormat)
	})
}

func TestBigNumbers_Registry(t *testing.T) {
	for name, registry := range map[string]Registry{"default": Default, "jsonschema2020": JSONSchema2020Registry, "new": NewFormats()} {
		t.Run(name, func(t *testing.T) {
			parsed, err := registry.Parse("bigint", testBigInt)
			require.NoError(t, err)
			assert.Equal(t, new(mustBigInt(t, testBigInt)), parsed)
			parsed, err = registry.Parse("bigfloat", testBigFloat)
			require.NoError(t, err)
			assert.Equal(t, new(mustBigFloat(t, testBigFloat)), parsed)

			assert.TrueT(t, registry.Validates("bigint", testBigInt))
			assert.FalseT(t, registry.Validates("bigint", testBigFloat))
			assert.TrueT(t, registry.Validates("bigfloat", testBigFloat))
			assert.FalseT(t, registry.Validates("bigfloat", "nope"))

			extended, ok := registry.(ExtendedRegistry)
			require.TrueT(t, ok)
			got, ok := extended.GoFormat(swaggerInteger, "bigint")
			require.TrueT(t, ok)
			assert.Equal(t, GoFormat{
				Format: "bigint", SwaggerType: swaggerInteger, GoType: "BigInt", PkgPath: strfmtPkg, PkgName: "strfmt",
				Underlying: UnderlyingOther, Zero: "BigInt{}", Ordered: OrderedCmp, MultipleOf: MultipleOfMethod, Registered: true,
				Validator: "IsBigInt", ValidatorPkgPath: strfmtPkg,
			}, got)
			got, ok = extended.GoFormat(swaggerNumber, "bigfloat")
			require.TrueT(t, ok)
			assert.Equal(t, GoFormat{
				Format: "bigfloat", SwaggerType: swaggerNumber, GoType: "BigFloat", PkgPath: strfmtPkg, PkgName: "strfmt",
				Underlying: UnderlyingOther, Zero: "BigFloat{}", Ordered: OrderedCmp, MultipleOf: MultipleOfMethod, Registered: true,
				Validator: "IsBigFloat", ValidatorPkgPath: strfmtPkg,
			}, got)
		})
	}
}
