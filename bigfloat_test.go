// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package strfmt

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func mustBigFloat(t *testing.T, str string) BigFloat {
	t.Helper()
	b, err := ParseBigFloat(str)
	require.NoError(t, err)

	return b
}

func TestParseBigFloat(t *testing.T) {
	for _, valid := range []string{
		"0", "1", "-1.5", "100000000000000000000", "0.000000000000000000001", "1e+400", "1.5e-400", "1e-300000", testBigFloat, "0." + strings.Repeat("7", maxNumberLength-2),
	} {
		assert.TrueT(t, IsBigFloat(valid))
		assert.EqualT(t, valid, mustBigFloat(t, valid).String())
	}

	for number, want := range map[string]string{
		"-0": "0", "0.0": "0", "0e99999999999999999999": "0", "1.10": "1.1", "-1.5E+3": "-1500", "12e-1": "1.2", "1.50e0": "1.5", "0.05e1": "0.5",
		"1000000000000000000000": "1e+21", "1e20": "100000000000000000000", "-0.0000000000000000000000125": "-1.25e-23",
	} {
		b := mustBigFloat(t, number)
		assert.EqualTf(t, want, b.String(), "%s", number)
		assert.TrueT(t, b == mustBigFloat(t, want))
	}

	for _, invalid := range []string{
		"", " 1", "+1", "01", ".5", "5.", "0x1p3", "Inf", "NaN", "nope", `"1"`, "null", "[1]",
		"1e500000000", "1e-500000002", "1e9999999999", "1e-9999999999", "1e99999999999999999999", "1e-99999999999999999999", strings.Repeat("9", maxNumberLength+1),
	} {
		assert.FalseTf(t, IsBigFloat(invalid), "%.20s", invalid)
		_, err := ParseBigFloat(invalid)
		require.ErrorIs(t, err, ErrFormat)
		assert.LessT(t, len(err.Error()), 300)
	}
}

// A server reads and writes such a number for each request: a big.Float takes 20s to write this one.
func TestBigFloat_SmallExponent(t *testing.T) {
	start := time.Now()
	var b BigFloat
	require.NoError(t, json.Unmarshal([]byte("1e-300000"), &b))
	data, err := json.Marshal(b)
	require.NoError(t, err)
	assert.EqualT(t, "1e-300000", string(data))
	assert.LessT(t, time.Since(start), 2*time.Second)
}

func TestBigFloat_JSON(t *testing.T) {
	var got struct {
		A BigFloat  `json:"a"`
		B *BigFloat `json:"b"`
		C *BigFloat `json:"c"`
	}
	const want = `{"a":1.1,"b":` + testBigFloat + `,"c":null}`
	require.NoError(t, json.Unmarshal([]byte(want), &got))
	data, err := json.Marshal(got)
	require.NoError(t, err)
	assert.EqualT(t, want, string(data))

	for _, invalid := range []string{`{"a":"1.5"}`, `{"a":true}`} {
		require.Errorf(t, json.Unmarshal([]byte(invalid), &got), "%s", invalid)
	}
}

func TestBigFloat_Float(t *testing.T) {
	assert.EqualT(t, testBigFloat, mustBigFloat(t, testBigFloat).Float().Text('g', -1))
	assert.EqualT(t, 0, BigFloat{}.Float().Sign())
	for _, limit := range []string{"9.9e499999999", "-1e-499999999"} {
		value := mustBigFloat(t, limit).Float()
		assert.FalseT(t, value.IsInf())
		assert.NotEqualT(t, 0, value.Sign())
	}

	b, err := NewBigFloat(big.NewFloat(0.1))
	require.NoError(t, err)
	assert.EqualT(t, "0.1", b.String())
	b, err = NewBigFloat(new(big.Float))
	require.NoError(t, err)
	assert.Equal(t, BigFloat{}, b)

	for _, invalid := range []*big.Float{nil, new(big.Float).SetInf(true)} {
		_, err = NewBigFloat(invalid)
		require.ErrorIs(t, err, ErrFormat)
	}
}

func TestBigFloat_Cmp(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"1.10", "1.1", 0},
		{"0.1", "0.1000000000000000000000000000000000000000", 0},
		{"0.1", "0.1000000000000000000000000000000000000001", -1},
		{"1e3", "1000", 0},
		{"-2", "1", -1},
		{"1e-300000", "0", 1},
		{"9999999999999999999", "9999999999999999998", 1},
		{"9999999999999999999", "0.1", 1},
		{"-9999999999999999999", "-1e19", 1},
		{strings.Repeat("7", 40), "7", 1},
		{"0", "0.0", 0},
	} {
		a, b := mustBigFloat(t, tc.a), mustBigFloat(t, tc.b)
		assert.EqualTf(t, tc.want, a.Cmp(b), "%s, %s", tc.a, tc.b)
		assert.EqualTf(t, -tc.want, b.Cmp(a), "%s, %s", tc.b, tc.a)
		assert.EqualT(t, tc.want == 0, a.Equal(b))
	}
}

func TestBigFloat_IsMultipleOf(t *testing.T) {
	digits := strings.Repeat("7", 100)
	for _, tc := range []struct {
		value, factor string
		want          bool
	}{
		{"0.3", "0.1", true},
		{"19.99", "0.01", true},
		{"-19.99", "0.01", true},
		{"19.99", "-0.01", true},
		{"19.995", "0.01", false},
		{"12345678901234.567", "0.01", false}, // true with a float64
		{"0", "0.01", true},
		{"1", "0", false},
		{"1500", "1.5e3", true},
		{"0.5", "1.5", false},
		{"1e400000000", "0.003", false},
		{"3e400000000", "0.003", true},
		{"7", "1e-300000", true},
		{"1e-300000", "7", false},
		{digits, "0.01", true},
		{digits, "7", true},
		{digits, "70", false},
		{digits, "3", false},
		{"7", digits, false},
		{"18446744073709551615", "5", true},
		{"9999999999999999999", "9", true},
		{"9999999999999999999", "9999999999999999998", false},
	} {
		assert.EqualTf(t, tc.want, mustBigFloat(t, tc.value).IsMultipleOf(mustBigFloat(t, tc.factor)), "%s, %s", tc.value, tc.factor)
	}
}

// Compares with big.Rat, which is exact, on both the fast path and the path for large numbers.
func TestBigFloat_ArithmeticProperties(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // reproducible numbers
	multiples := 0
	for range 20_000 {
		number := func() string { return fmt.Sprintf("%de%d", random.IntN(3000)-500, random.IntN(9)-5) }
		a, b := number(), number()
		x, y := mustBigFloat(t, a), mustBigFloat(t, b)
		ratX, ok := new(big.Rat).SetString(a)
		require.TrueT(t, ok)
		ratY, ok := new(big.Rat).SetString(b)
		require.TrueT(t, ok)

		require.EqualTf(t, ratX.Cmp(ratY), x.Cmp(y), "%s, %s", a, b)
		require.EqualTf(t, ratX.Cmp(ratY), x.decimal().cmp(y.decimal()), "%s, %s", a, b)
		if ratY.Sign() == 0 {
			continue
		}

		want := new(big.Rat).Quo(ratX, ratY).IsInt()
		require.EqualTf(t, want, x.IsMultipleOf(y), "%s, %s", a, b)
		if want {
			multiples++
		}
		if ratX.Sign() != 0 {
			d, ok := parseDecimal(a)
			require.TrueT(t, ok)
			factor, ok := parseDecimal(b)
			require.TrueT(t, ok)
			require.EqualTf(t, want, d.isMultipleOf(factor), "%s, %s", a, b)
		}
	}
	assert.GreaterT(t, multiples, 100)
}

func BenchmarkNumbers(b *testing.B) {
	price, cent := BigFloat{text: "19.99"}, BigFloat{text: "0.01"}
	long, exponent := BigFloat{text: strings.Repeat("7", 40)}, BigFloat{text: "1e+400000000"}
	b.Run("BigFloat.IsMultipleOf/small", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			price.IsMultipleOf(cent)
		}
	})
	b.Run("BigFloat.IsMultipleOf/40 digits", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			long.IsMultipleOf(cent)
		}
	})
	b.Run("BigFloat.IsMultipleOf/exponent", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			exponent.IsMultipleOf(cent)
		}
	})
	b.Run("BigFloat.Cmp/small", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			price.Cmp(cent)
		}
	})
	b.Run("BigFloat.Cmp/40 digits", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			long.Cmp(cent)
		}
	})
	b.Run("ParseBigFloat/small", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = ParseBigFloat("19.99")
		}
	})
	small, two := NewBigInt(big.NewInt(1234)), NewBigInt(big.NewInt(2))
	b.Run("BigInt.IsMultipleOf/small", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			small.IsMultipleOf(two)
		}
	})
	b.Run("ParseBigInt/small", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = ParseBigInt("1234")
		}
	})
}

func TestBigFloat_Scan(t *testing.T) {
	for _, tc := range []struct {
		raw  any
		want string
	}{
		{nil, "0"}, {int64(-5), "-5"}, {1.5, "1.5"}, {1e300, "1e+300"}, {testBigFloat, testBigFloat}, {[]byte("1.10"), "1.1"},
	} {
		var b BigFloat
		require.NoError(t, b.Scan(tc.raw))
		assert.EqualT(t, tc.want, b.String())

		value, err := b.Value()
		require.NoError(t, err)
		assert.Equal(t, tc.want, value)
	}

	b := mustBigFloat(t, "3")
	for _, invalid := range []any{true, "x", []byte("x"), math.NaN(), math.Inf(1)} {
		require.ErrorIs(t, b.Scan(invalid), ErrFormat)
		assert.EqualT(t, "3", b.String())
	}

	clone := b.DeepCopy()
	assert.TrueT(t, clone.Equal(b))
	assert.Nil(t, (*BigFloat)(nil).DeepCopy())
}
