package schema

import (
	"encoding/binary"

	"github.com/patelvndn/goDB/internal/btree/schema/types"
)

const (
	SEPARATOR = "|"
)

type colHolder struct {
	csize  uint8
	dtsize uint8
	cname  string
	dtype  dataType
}

func (sr *colHolder) size() int {
	return binary.Size(sr.csize) + binary.Size(sr.dtsize) + len(sr.cname) + len(sr.dtype)
}

// want f^-1(g(n)) = n
// f(n)
func Encode(s *schema) []byte {
	// run length encoded strings, sz = len(s), separator, len(s)
	cols := make([]*colHolder, len(s.Columns))
	sz := 0
	// we know its a valid schema
	for i := range len(s.Columns) {
		cols[i] = &colHolder{
			csize:  uint8(len(s.Columns[i])),
			dtsize: uint8(len(s.Types[i])),
			cname:  s.Columns[i],
			dtype:  s.Types[i],
		}
		sz += cols[i].size()
	}

	payload := make([]byte, sz)
	w_ptr := 0
	for _, c := range cols {
		// encode byte, encode str, encode byte, encode str
		w_ptr += encodeRleString(payload[w_ptr:], c.csize, c.cname)
		w_ptr += encodeRleString(payload[w_ptr:], c.dtsize, string(c.dtype))
	}

	return payload
}

func encodeRleString(payload []byte, size uint8, s string) int {
	payload[0] = size
	return 1 + copy(payload[1:1+int(size)], s)
}

// g(n)
func Decode(payload []byte) *schema {
	columns := make([]string, 0)
	dataTypes := make([]dataType, 0)

	r_ptr := 0

	for r_ptr < len(payload) {
		col := decodeRleString(payload, r_ptr)
		r_ptr += len(col) + 1
		dt := decodeRleString(payload, r_ptr)
		r_ptr += len(dt) + 1
		columns = append(columns, col)
		dataType := types.GetTypeIfExists(dt)
		if dataType == "" {
			return nil
		}
		dataTypes = append(dataTypes, dataType)
	}

	return &schema{
		Columns: columns,
		Types:   dataTypes,
		PK:      0,
	}
}

func decodeRleString(payload []byte, i int) string {
	if i >= len(payload) {
		return "" // dont panic? silently discard error, i dont like this
	}
	sz := uint8(payload[i])
	if i+1+int(sz) > len(payload) {
		return ""
	}
	return string(payload[i+1 : i+1+int(sz)])
}
