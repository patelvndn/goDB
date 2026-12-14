package schema

import (
	"bytes"
	"math/rand"
	"strings"
	"testing"

	"github.com/patelvndn/goDB/internal/btree/schema/types"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// validTypes are the type names that New accepts.
var validTypes = []string{
	string(types.STRING),
	string(types.INT),
	string(types.DATE),
	string(types.BOOL),
}

// newTestSchema builds a schema directly from plain strings (bypassing New),
// so the codec tests don't depend on New's behavior.
func newTestSchema(cols, typeNames []string) *schema {
	ts := make([]dataType, len(typeNames))
	for i, tn := range typeNames {
		ts[i] = dataType(tn)
	}
	return &schema{Columns: cols, Types: ts, PK: 0}
}

// assertSchemaEqual compares schemas element by element, so a nil slice and an
// empty slice are treated as equal.
func assertSchemaEqual(t *testing.T, got, want *schema) {
	t.Helper()

	if got == nil || want == nil {
		if got != want {
			t.Fatalf("schema mismatch: got %v, want %v", got, want)
		}
		return
	}
	if len(got.Columns) != len(want.Columns) {
		t.Fatalf("got %d columns, want %d (got %v, want %v)",
			len(got.Columns), len(want.Columns), got.Columns, want.Columns)
	}
	if len(got.Types) != len(want.Types) {
		t.Fatalf("got %d types, want %d (got %v, want %v)",
			len(got.Types), len(want.Types), got.Types, want.Types)
	}
	for i := range want.Columns {
		if got.Columns[i] != want.Columns[i] {
			t.Errorf("Columns[%d] = %q, want %q", i, got.Columns[i], want.Columns[i])
		}
		if got.Types[i] != want.Types[i] {
			t.Errorf("Types[%d] = %q, want %q", i, got.Types[i], want.Types[i])
		}
	}
	if got.PK != want.PK {
		t.Errorf("PK = %d, want %d", got.PK, want.PK)
	}
}

// ---------------------------------------------------------------------------
// Encode
//
// Expected wire format, repeated once per column:
//   [len(name)] [name bytes] [len(type)] [type bytes]
// ---------------------------------------------------------------------------

func TestEncode(t *testing.T) {
	tests := []struct {
		name      string
		cols      []string
		typeNames []string
		want      []byte
	}{
		{
			name: "empty schema",
			want: []byte{},
		},
		{
			name:      "single column",
			cols:      []string{"id"},
			typeNames: []string{"int"},
			want:      []byte{2, 'i', 'd', 3, 'i', 'n', 't'},
		},
		{
			name:      "multiple columns keep their order",
			cols:      []string{"id", "name"},
			typeNames: []string{"int", "string"},
			want: []byte{
				2, 'i', 'd', 3, 'i', 'n', 't',
				4, 'n', 'a', 'm', 'e', 6, 's', 't', 'r', 'i', 'n', 'g',
			},
		},
		{
			name:      "every supported type",
			cols:      []string{"a", "b", "c", "d"},
			typeNames: []string{"string", "int", "date", "bool"},
			want: []byte{
				1, 'a', 6, 's', 't', 'r', 'i', 'n', 'g',
				1, 'b', 3, 'i', 'n', 't',
				1, 'c', 4, 'd', 'a', 't', 'e',
				1, 'd', 4, 'b', 'o', 'o', 'l',
			},
		},
		{
			name:      "empty column name",
			cols:      []string{""},
			typeNames: []string{"int"},
			want:      []byte{0, 3, 'i', 'n', 't'},
		},
		{
			name:      "separator character in a name is not special",
			cols:      []string{"a|b"},
			typeNames: []string{"int"},
			want:      []byte{3, 'a', '|', 'b', 3, 'i', 'n', 't'},
		},
		{
			name:      "length prefix counts bytes, not runes",
			cols:      []string{"é"}, // 2 bytes in UTF-8: 0xC3 0xA9
			typeNames: []string{"int"},
			want:      []byte{2, 0xC3, 0xA9, 3, 'i', 'n', 't'},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Encode(newTestSchema(tc.cols, tc.typeNames))
			if !bytes.Equal(got, tc.want) {
				t.Errorf("Encode() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEncodeMaxLengthColumnName(t *testing.T) {
	name := strings.Repeat("c", 255) // largest length a uint8 prefix can express

	got := Encode(newTestSchema([]string{name}, []string{"int"}))

	want := append([]byte{255}, name...)
	want = append(want, 3, 'i', 'n', 't')

	if !bytes.Equal(got, want) {
		t.Errorf("Encode() with a 255-byte column name: got len %d, want len %d (or contents differ)",
			len(got), len(want))
	}
}

func TestEncodePayloadLength(t *testing.T) {
	cols := []string{"id", "name", "created_at", "active"}
	typeNames := []string{"int", "string", "date", "bool"}

	// each column costs: 1 length byte + name + 1 length byte + type
	want := 0
	for i := range cols {
		want += 1 + len(cols[i]) + 1 + len(typeNames[i])
	}

	got := Encode(newTestSchema(cols, typeNames))
	if len(got) != want {
		t.Errorf("len(Encode()) = %d, want %d", len(got), want)
	}
}

func TestEncodeDoesNotMutateSchema(t *testing.T) {
	s := newTestSchema([]string{"id", "name"}, []string{"int", "string"})
	before := newTestSchema([]string{"id", "name"}, []string{"int", "string"})

	_ = Encode(s)

	assertSchemaEqual(t, s, before)
}

// ---------------------------------------------------------------------------
// Decode
// ---------------------------------------------------------------------------

func TestDecode(t *testing.T) {
	tests := []struct {
		name          string
		payload       []byte
		wantCols      []string
		wantTypeNames []string
	}{
		{
			name:    "nil payload gives an empty schema",
			payload: nil,
		},
		{
			name:    "empty payload gives an empty schema",
			payload: []byte{},
		},
		{
			name:          "single column",
			payload:       []byte{2, 'i', 'd', 3, 'i', 'n', 't'},
			wantCols:      []string{"id"},
			wantTypeNames: []string{"int"},
		},
		{
			name: "multiple columns keep their order",
			payload: []byte{
				2, 'i', 'd', 3, 'i', 'n', 't',
				4, 'n', 'a', 'm', 'e', 6, 's', 't', 'r', 'i', 'n', 'g',
			},
			wantCols:      []string{"id", "name"},
			wantTypeNames: []string{"int", "string"},
		},
		{
			name: "every supported type",
			payload: []byte{
				1, 'a', 6, 's', 't', 'r', 'i', 'n', 'g',
				1, 'b', 3, 'i', 'n', 't',
				1, 'c', 4, 'd', 'a', 't', 'e',
				1, 'd', 4, 'b', 'o', 'o', 'l',
			},
			wantCols:      []string{"a", "b", "c", "d"},
			wantTypeNames: []string{"string", "int", "date", "bool"},
		},
		{
			name:          "empty column name",
			payload:       []byte{0, 3, 'i', 'n', 't'},
			wantCols:      []string{""},
			wantTypeNames: []string{"int"},
		},
		{
			name:          "separator character in a name is just data",
			payload:       []byte{3, 'a', '|', 'b', 3, 'i', 'n', 't'},
			wantCols:      []string{"a|b"},
			wantTypeNames: []string{"int"},
		},
		{
			name:          "multi-byte utf-8 name",
			payload:       []byte{2, 0xC3, 0xA9, 3, 'i', 'n', 't'},
			wantCols:      []string{"é"},
			wantTypeNames: []string{"int"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Decode(tc.payload)
			if got == nil {
				t.Fatal("Decode() returned nil, want a schema")
			}
			assertSchemaEqual(t, got, newTestSchema(tc.wantCols, tc.wantTypeNames))
		})
	}
}

func TestDecodeMaxLengthColumnName(t *testing.T) {
	name := strings.Repeat("c", 255)

	payload := append([]byte{255}, name...)
	payload = append(payload, 3, 'i', 'n', 't')

	got := Decode(payload)
	if got == nil {
		t.Fatal("Decode() returned nil, want a schema")
	}
	assertSchemaEqual(t, got, newTestSchema([]string{name}, []string{"int"}))
}

// Assumptions: Decode has no error return, so nil is its signal for a payload
// it can't make sense of, and it never panics on bad input. The "unknown type"
// case further assumes Decode validates type names the way New does.
func TestDecodeMalformedPayload(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
	}{
		{"name length runs past the end", []byte{5, 'i', 'd'}},
		{"type length byte is missing", []byte{2, 'i', 'd'}},
		{"type length runs past the end", []byte{2, 'i', 'd', 4, 'i', 'n'}},
		{"second column is truncated", []byte{2, 'i', 'd', 3, 'i', 'n', 't', 4, 'n', 'a'}},
		{"lone length byte", []byte{1}},
		{"unknown type name", []byte{2, 'i', 'd', 3, 'f', 'o', 'o'}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Decode() panicked on malformed input: %v", r)
				}
			}()

			if got := Decode(tc.payload); got != nil {
				t.Errorf("Decode(%v) = %+v, want nil", tc.payload, got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Round trip: Decode(Encode(s)) == s
// ---------------------------------------------------------------------------

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name      string
		cols      []string
		typeNames []string
	}{
		{"empty schema", nil, nil},
		{"single column", []string{"id"}, []string{"int"}},
		{"several columns", []string{"id", "name", "created_at", "active"}, []string{"int", "string", "date", "bool"}},
		{"every supported type", []string{"a", "b", "c", "d"}, validTypes},
		{"empty column name", []string{"", "x"}, []string{"int", "int"}},
		{"separator in names", []string{"a|b", "|"}, []string{"int", "string"}},
		{"multi-byte utf-8", []string{"naïve", "日本語"}, []string{"string", "string"}},
		{"duplicate column names", []string{"id", "id"}, []string{"int", "string"}},
		{"max length column name", []string{strings.Repeat("a", 255)}, []string{"int"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := newTestSchema(tc.cols, tc.typeNames)

			got := Decode(Encode(in))
			if got == nil {
				t.Fatal("Decode(Encode(s)) returned nil")
			}
			assertSchemaEqual(t, got, in)
		})
	}
}

// Random schemas with arbitrary bytes in every column name (including 0x00 and
// '|'), since the format is length-prefixed and must not depend on a delimiter.
func TestRoundTripRandom(t *testing.T) {
	const seed = 1
	rng := rand.New(rand.NewSource(seed))

	randName := func() string {
		b := make([]byte, rng.Intn(256)) // 0..255 bytes
		for i := range b {
			b[i] = byte(rng.Intn(256))
		}
		return string(b)
	}

	for iter := 0; iter < 500; iter++ {
		n := rng.Intn(20)
		cols := make([]string, n)
		typeNames := make([]string, n)
		for i := 0; i < n; i++ {
			cols[i] = randName()
			typeNames[i] = validTypes[rng.Intn(len(validTypes))]
		}
		in := newTestSchema(cols, typeNames)

		got := Decode(Encode(in))
		if got == nil {
			t.Fatalf("iteration %d (seed %d): Decode(Encode(s)) returned nil", iter, seed)
		}
		assertSchemaEqual(t, got, in)
		if t.Failed() {
			t.Fatalf("round trip failed on iteration %d (seed %d)", iter, seed)
		}
	}
}
