// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package strfmt

import (
	"encoding/json"
	"go/token"
	"math/big"
	"reflect"
	"strconv"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/go-viper/mapstructure/v2"
)

const strfmtPkg = "github.com/go-openapi/strfmt"

// IntDuration is a number format on a native type.
type IntDuration int64

func (d IntDuration) String() string               { return strconv.FormatInt(int64(d), 10) }
func (d IntDuration) MarshalJSON() ([]byte, error) { return []byte(d.String()), nil }
func (d *IntDuration) UnmarshalJSON(data []byte) error {
	v, err := strconv.ParseInt(string(data), 10, 64)
	*d = IntDuration(v)

	return err
}

// Decimal is a number format on a struct, with a Cmp method that takes a value.
type Decimal struct{ rat big.Rat }

func (d Decimal) Cmp(other Decimal) int        { return d.rat.Cmp(&other.rat) }
func (d Decimal) String() string               { return d.rat.FloatString(2) }
func (d Decimal) MarshalJSON() ([]byte, error) { return []byte(d.String()), nil }
func (d *Decimal) UnmarshalJSON(data []byte) error {
	if _, ok := d.rat.SetString(string(data)); !ok {
		return ErrFormat
	}

	return nil
}

// QuotedDecimal writes a JSON string, like many decimal types.
type QuotedDecimal struct{ Decimal }

func (d QuotedDecimal) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

// UnitDuration writes a JSON number, but its String method adds a unit.
type UnitDuration struct{ IntDuration }

func (d UnitDuration) String() string { return d.IntDuration.String() + "s" }

func anyNumber(string) bool { return true }

func newExtended(t *testing.T) ExtendedRegistry { //nolint:ireturn // tests the interface
	t.Helper()
	registry, ok := NewFormats().(ExtendedRegistry)
	require.TrueT(t, ok)

	return registry
}

func TestCloneRegistry(t *testing.T) {
	t.Run("the copy and the original are independent", func(t *testing.T) {
		original := newExtended(t)
		clone, ok := CloneRegistry(original)
		require.TrueT(t, ok)

		clone.Add("only-clone", new(Email), IsEmail)
		clone.Add("email", new(Hostname), IsHostname)
		require.TrueT(t, clone.DelByName("uuid"))
		assert.FalseT(t, original.ContainsName("only-clone"))
		assert.TrueT(t, original.ContainsName("uuid"))
		goType, _ := original.GetType("email")
		assert.EqualT(t, reflect.TypeFor[Email](), goType)

		original.Add("only-original", new(Email), IsEmail)
		assert.FalseT(t, clone.ContainsName("only-original"))
	})

	t.Run("the copy keeps the formats of the original", func(t *testing.T) {
		original := newExtended(t)
		original.Add("sku", new(Email), IsEmail)
		require.NoError(t, original.AddNumber(swaggerNumber, "decimal", new(Decimal), anyNumber))
		clone, ok := CloneRegistry(original)
		require.TrueT(t, ok)

		assert.TrueT(t, clone.Validates("sku", "a@example.com"))
		assert.FalseT(t, clone.Validates("sku", "nope"))
		_, ok = clone.GoFormat(swaggerNumber, "decimal")
		assert.TrueT(t, ok)
	})

	t.Run("the copy normalizes names like the original", func(t *testing.T) {
		clone, ok := CloneRegistry(JSONSchema2020Registry)
		require.TrueT(t, ok)
		assert.TrueT(t, clone.Validates("duration", "P2W"))
		assert.FalseT(t, clone.Validates("duration", "2 weeks"))

		clone, ok = CloneRegistry(Default)
		require.TrueT(t, ok)
		assert.TrueT(t, clone.Validates("duration", "2 weeks"))
		assert.FalseT(t, clone.Validates("duration", "P2W"))
	})

	t.Run("another implementation has no copy", func(t *testing.T) {
		for _, registry := range []Registry{nil, (*defaultFormats)(nil), struct{ Registry }{Default}} {
			clone, ok := CloneRegistry(registry)
			assert.FalseT(t, ok)
			assert.Nil(t, clone)
		}
	})
}

func TestGoFormatDefaults(t *testing.T) {
	text := func(goType string) GoFormat {
		return GoFormat{GoType: goType, Underlying: UnderlyingString, Zero: goType + `("")`}
	}
	opaque := func(goType, zero string) GoFormat {
		return GoFormat{GoType: goType, Underlying: UnderlyingOther, Zero: zero}
	}

	expected := map[string]GoFormat{
		"uri":              text("URI"),
		"email":            text("Email"),
		"hostname":         text("Hostname"),
		"ipv4":             text("IPv4"),
		"ipv6":             text("IPv6"),
		"cidr":             text("CIDR"),
		"mac":              text("MAC"),
		"uuid":             text("UUID"),
		"uuid3":            text("UUID3"),
		"uuid4":            text("UUID4"),
		"uuid5":            text("UUID5"),
		"uuid7":            text("UUID7"),
		"isbn":             text("ISBN"),
		"isbn10":           text("ISBN10"),
		"isbn13":           text("ISBN13"),
		"creditcard":       text("CreditCard"),
		"ssn":              text("SSN"),
		"password":         text("Password"),
		"hexcolor":         {GoType: "HexColor", Underlying: UnderlyingString, Zero: `HexColor("#000000")`},
		"rgbcolor":         {GoType: "RGBColor", Underlying: UnderlyingString, Zero: `RGBColor("rgb(0,0,0)")`},
		"byte":             opaque("Base64", "Base64([]byte(nil))"),
		"binary":           opaque("Binary", "Binary(nil)"),
		"date":             opaque("Date", "Date{}"),
		"date-time":        opaque("DateTime", "DateTime{}"),
		"datetime":         opaque("DateTime", "DateTime{}"),
		"bsonobjectid":     opaque("ObjectId", "ObjectId{}"),
		"objectid":         opaque("ObjectId", "ObjectId{}"),
		"ObjectId":         opaque("ObjectId", "ObjectId{}"),
		"ulid":             opaque("ULID", "ULID{}"),
		"currency":         opaque("Currency", "Currency{}"),
		"country":          opaque("Country", "Country{}"),
		"duration":         {GoType: "Duration", Underlying: UnderlyingInteger, Zero: "Duration(0)"},
		"duration-human":   {GoType: "Duration", Underlying: UnderlyingInteger, Zero: "Duration(0)"},
		"duration-iso8601": {GoType: "DurationISO8601", Underlying: UnderlyingInteger, Zero: "DurationISO8601(0)"},
	}

	// the validators of the other formats are not exported
	validators := map[string]string{
		"email": "IsEmail", "hostname": "IsHostname",
		"uuid": "IsUUID", "uuid3": "IsUUID3", "uuid4": "IsUUID4", "uuid5": "IsUUID5", "uuid7": "IsUUID7", "ulid": "IsULID",
		"date": "IsDate", "date-time": "IsDateTime", "datetime": "IsDateTime",
		"duration": "IsDuration", "duration-human": "IsDuration", "duration-iso8601": "IsDurationISO8601",
		"bsonobjectid": "IsBSONObjectID", "objectid": "IsBSONObjectID", "ObjectId": "IsBSONObjectID",
		"currency": "IsCurrency", "country": "IsCountry",
	}

	registry := newExtended(t)
	normalized := make(map[string]struct{}, len(expected))
	for format, want := range expected {
		normalized[DefaultNameNormalizer(format)] = struct{}{}

		t.Run(format, func(t *testing.T) {
			want.Format = format
			want.SwaggerType = swaggerString
			want.PkgPath = strfmtPkg
			want.PkgName = "strfmt"
			want.Ordered = OrderedNone
			want.Registered = true
			if validator, ok := validators[format]; ok {
				want.Validator, want.ValidatorPkgPath = validator, strfmtPkg
			}

			got, ok := registry.GoFormat(swaggerString, format)
			require.TrueT(t, ok)
			assert.Equal(t, want, got)
			assert.EqualT(t, want.Underlying != UnderlyingOther, got.IsScalar())

			for _, other := range []string{swaggerInteger, swaggerNumber, "boolean", ""} {
				_, ok = registry.GoFormat(other, format)
				assert.FalseT(t, ok)
				_, ok = registry.FormatType(other, format)
				assert.FalseT(t, ok)
			}
		})
	}

	defaults, ok := Default.(*defaultFormats)
	require.TrueT(t, ok)
	for _, known := range defaults.data {
		if known.SwaggerType != swaggerString {
			continue // see TestBigNumbers_Registry
		}
		if known.Name == "testformat" { // registered by another test
			continue
		}
		assert.MapContainsT(t, normalized, known.Name, "this test does not cover format %q", known.OrigName)
	}
}

// Checker has methods that validate a format.
type Checker struct{}

func (Checker) Check(string) bool         { return true }
func (*Checker) CheckPointer(string) bool { return true }

func CheckAny[T any](string) bool { return true }

//nolint:gochecknoglobals // the test needs variables of a package
var (
	SameAsIsEmail = IsEmail
	CheckLiteral  = func(string) bool { return true }
)

func TestGoFormatValidator(t *testing.T) {
	for name, tc := range map[string]struct {
		validator Validator
		want      string
		wantPkg   string
	}{
		"exported function":              {IsEmail, "IsEmail", strfmtPkg},
		"function of another package":    {token.IsExported, "IsExported", "go/token"},
		"variable that holds a function": {SameAsIsEmail, "IsEmail", strfmtPkg},
		"variable with a literal":        {CheckLiteral, "", ""},
		"unexported function":            {isIPv4, "", ""},
		"closure":                        {func(text string) bool { return !IsEmail(text) }, "", ""},
		"method":                         {Checker{}.Check, "", ""},
		"method of a pointer":            {new(Checker).CheckPointer, "", ""},
		"generic function":               {CheckAny[int], "", ""},
		"nil":                            {nil, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			registry := newExtended(t)
			registry.Add("checked", new(Email), tc.validator)

			got, ok := registry.GoFormat(swaggerString, "checked")
			require.TrueT(t, ok)
			assert.EqualT(t, tc.want, got.Validator)
			assert.EqualT(t, tc.wantPkg, got.ValidatorPkgPath)
		})
	}

	t.Run("a new registration replaces the validator", func(t *testing.T) {
		registry := newExtended(t)
		registry.Add("email", new(Email), IsHostname)

		got, ok := registry.GoFormat(swaggerString, "email")
		require.TrueT(t, ok)
		assert.EqualT(t, "IsHostname", got.Validator)
	})
}

func TestGoFormatUnknown(t *testing.T) {
	registry := newExtended(t)
	_, ok := registry.GoFormat(swaggerString, "nope")
	assert.FalseT(t, ok)

	t.Run("generated code can't name an unexported type", func(t *testing.T) {
		tf := testFormat("")
		registry.Add("private", &tf, isTestFormat)

		_, ok := registry.FormatType(swaggerString, "private")
		assert.TrueT(t, ok)
		_, ok = registry.GoFormat(swaggerString, "private")
		assert.FalseT(t, ok)
	})

	t.Run("generated code can't name a generic type", func(t *testing.T) {
		var lenient ISODuration[DurationLenient]
		registry.Add("lenient", &lenient, IsDurationISO8601)

		_, ok := registry.GoFormat(swaggerString, "lenient")
		assert.FalseT(t, ok)
	})
}

func TestSchemaInfo(t *testing.T) {
	registry := newExtended(t)

	for _, tc := range []struct {
		goType reflect.Type
		format string
	}{
		{reflect.TypeFor[DateTime](), "date-time"},
		{reflect.TypeFor[*DateTime](), "date-time"},
		{reflect.TypeFor[UUID](), "uuid"},
		{reflect.TypeFor[Duration](), "duration"},
		{reflect.TypeFor[DurationISO8601](), "duration-iso8601"},
		{reflect.TypeFor[ObjectId](), "bsonobjectid"}, // not one of its aliases
	} {
		t.Run(tc.goType.String(), func(t *testing.T) {
			swaggerType, format, ok := registry.SchemaInfo(tc.goType)
			require.TrueT(t, ok)
			assert.EqualT(t, swaggerString, swaggerType)
			assert.EqualT(t, tc.format, format)
		})
	}

	for _, unknown := range []reflect.Type{nil, reflect.TypeFor[string](), reflect.TypeFor[**Date]()} {
		_, _, ok := registry.SchemaInfo(unknown)
		assert.FalseT(t, ok)
	}

	t.Run("the first format registered for a type wins", func(t *testing.T) {
		registry.Add("my-date", &Date{}, IsDate)
		_, format, ok := registry.SchemaInfo(reflect.TypeFor[Date]())
		require.TrueT(t, ok)
		assert.EqualT(t, "date", format)
	})
}

// Every format returned by SchemaInfo must resolve to the same Go type in the same registry.
func TestSchemaInfoRoundTrip(t *testing.T) {
	for name, registry := range map[string]Registry{"default": Default, "jsonschema2020": JSONSchema2020Registry} {
		t.Run(name, func(t *testing.T) {
			formats, ok := registry.(*defaultFormats)
			require.TrueT(t, ok)

			for _, known := range formats.data {
				swaggerType, format, ok := formats.SchemaInfo(known.Type)
				require.TrueT(t, ok)
				goType, ok := formats.FormatType(swaggerType, format)
				require.TrueT(t, ok)
				assert.Equal(t, known.Type, goType, "format %q", format)
			}
		})
	}
}

// Factor has an IsMultipleOf method that takes a pointer.
type Factor struct{ Decimal }

func (f *Factor) IsMultipleOf(*Factor) bool { return true }

func TestDivisibility(t *testing.T) {
	for _, tc := range []struct {
		goType reflect.Type
		want   Divisibility
	}{
		{reflect.TypeFor[BigInt](), MultipleOfMethod},
		{reflect.TypeFor[BigFloat](), MultipleOfMethod},
		{reflect.TypeFor[Factor](), MultipleOfMethodPointer},
		{reflect.TypeFor[IntDuration](), MultipleOfNative},
		{reflect.TypeFor[Decimal](), MultipleOfNone},
		{reflect.TypeFor[big.Int](), MultipleOfNone},
	} {
		assert.EqualTf(t, tc.want, divisibilityOf(swaggerNumber, tc.goType), "%v", tc.goType)
		assert.EqualT(t, MultipleOfNone, divisibilityOf(swaggerString, tc.goType))
	}
}

func TestAddNumber(t *testing.T) {
	registry := newExtended(t)
	require.NoError(t, registry.AddNumber(swaggerInteger, "int-duration", new(IntDuration), anyNumber))
	require.NoError(t, registry.AddNumber(swaggerNumber, "decimal", new(Decimal), anyNumber))
	require.NoError(t, registry.AddNumber(swaggerInteger, "big-int", new(big.Int), anyNumber))

	t.Run("describes the Go type", func(t *testing.T) {
		for _, want := range []GoFormat{
			{
				Format: "int-duration", SwaggerType: swaggerInteger, GoType: "IntDuration", PkgPath: strfmtPkg, PkgName: "strfmt",
				Underlying: UnderlyingInteger, Zero: "IntDuration(0)", Ordered: OrderedNative, MultipleOf: MultipleOfNative, Registered: true,
			},
			{
				Format: "decimal", SwaggerType: swaggerNumber, GoType: "Decimal", PkgPath: strfmtPkg, PkgName: "strfmt",
				Underlying: UnderlyingOther, Zero: "Decimal{}", Ordered: OrderedCmp, Registered: true,
			},
			{
				Format: "big-int", SwaggerType: swaggerInteger, GoType: "Int", PkgPath: "math/big", PkgName: "big",
				Underlying: UnderlyingOther, Zero: "Int{}", Ordered: OrderedCmpPointer, Registered: true,
			},
		} {
			got, ok := registry.GoFormat(want.SwaggerType, want.Format)
			require.TrueT(t, ok)
			assert.Equal(t, want, got)

			_, ok = registry.GoFormat(swaggerString, want.Format)
			assert.FalseT(t, ok)
		}
	})

	t.Run("finds the format of the Go type", func(t *testing.T) {
		swaggerType, format, ok := registry.SchemaInfo(reflect.TypeFor[Decimal]())
		require.TrueT(t, ok)
		assert.EqualT(t, swaggerNumber, swaggerType)
		assert.EqualT(t, "decimal", format)
	})

	t.Run("parses JSON numbers only", func(t *testing.T) {
		parsed, err := registry.Parse("decimal", "-1.50")
		require.NoError(t, err)
		value, ok := parsed.(*Decimal)
		require.TrueT(t, ok)
		assert.EqualT(t, "-1.50", value.String())

		for _, invalid := range []string{"", `"1.5"`, "abc", "null", " 1", "1 ", "+1", "01", "1/3", "[1]"} {
			_, err := registry.Parse("decimal", invalid)
			require.ErrorIs(t, err, ErrFormat, "%q", invalid)
		}
		_, err = registry.Parse("int-duration", "1.5")
		require.Error(t, err)
	})

	t.Run("passes the original digits to the validator", func(t *testing.T) {
		require.NoError(t, registry.AddNumber(swaggerNumber, "decimal", new(Decimal), func(data string) bool { return data == "1.10" }))
		assert.TrueT(t, registry.Validates("decimal", "1.10"))
		assert.FalseT(t, registry.Validates("decimal", "1.1"))
	})

	t.Run("the mapstructure hook does not decode a string into a number", func(t *testing.T) {
		var target struct{ Value big.Int }
		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{DecodeHook: registry.MapStructureHookFunc(), Result: &target})
		require.NoError(t, err)
		require.Error(t, decoder.Decode(map[string]any{"Value": "12"}))
	})

	t.Run("does not change the default registry", func(t *testing.T) {
		assert.FalseT(t, Default.ContainsName("decimal"))
	})
}

func TestAddNumberErrors(t *testing.T) {
	registry := newExtended(t)
	require.NoError(t, registry.AddNumber(swaggerNumber, "decimal", new(Decimal), anyNumber))

	for _, tc := range []struct {
		title, swaggerType, name string
		format                   NumberFormat
		validator                Validator
	}{
		{"string type", swaggerString, "new", new(IntDuration), anyNumber},
		{"unknown type", "decimal", "new", new(IntDuration), anyNumber},
		{"no format", swaggerInteger, "new", nil, anyNumber},
		{"nil format", swaggerInteger, "new", (*IntDuration)(nil), anyNumber},
		{"no validator", swaggerInteger, "new", new(IntDuration), nil},
		{"MarshalJSON writes a string", swaggerNumber, "new", new(QuotedDecimal), anyNumber},
		{"String writes a unit", swaggerInteger, "new", new(UnitDuration), anyNumber},
		{"name of a string format", swaggerInteger, "duration", new(IntDuration), anyNumber},
		{"name of a number format", swaggerInteger, "decimal", new(IntDuration), anyNumber},
		{"Go type of a number format", swaggerInteger, "new", new(Decimal), anyNumber},
	} {
		t.Run(tc.title, func(t *testing.T) {
			err := registry.AddNumber(tc.swaggerType, tc.name, tc.format, tc.validator)
			require.ErrorIs(t, err, ErrFormat)
			t.Log(err)
			assert.FalseT(t, registry.ContainsName("new"))
		})
	}

	goType, ok := registry.FormatType(swaggerNumber, "decimal")
	require.TrueT(t, ok)
	assert.Equal(t, reflect.TypeFor[Decimal](), goType)
}

// TextNumber implements both [Format] and [NumberFormat].
type TextNumber struct{ IntDuration }

func (d TextNumber) MarshalText() ([]byte, error)     { return d.MarshalJSON() }
func (d *TextNumber) UnmarshalText(data []byte) error { return d.UnmarshalJSON(data) }

func TestAddConflict(t *testing.T) {
	registry := newExtended(t)
	require.NoError(t, registry.AddNumber(swaggerInteger, "text-number", new(TextNumber), anyNumber))

	t.Run("name of a number format", func(t *testing.T) {
		assert.Panics(t, func() { registry.Add("text-number", &Date{}, IsDate) })
	})
	t.Run("Go type of a number format", func(t *testing.T) {
		assert.Panics(t, func() { registry.Add("new", new(TextNumber), anyNumber) })
	})

	// The registry is unchanged and its lock is released.
	assert.FalseT(t, registry.ContainsName("new"))
	goType, ok := registry.FormatType(swaggerInteger, "text-number")
	require.TrueT(t, ok)
	assert.Equal(t, reflect.TypeFor[TextNumber](), goType)

	assert.FalseT(t, registry.Add("date", &DateTime{}, IsDateTime), "a string format may replace another one")
}
