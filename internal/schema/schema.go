package schema

import (
	"errors"
	"fmt"

	"github.com/patelvndn/goDB/internal/schema/types"
)

type dataType = types.DataType

type schema struct {
	Columns []string
	Types   []dataType
	PK      int
}

// post parser will create this
func New(cNames []string, cTypes []string) (*schema, error) {
	if len(cNames) != len(cTypes) {
		return nil, errors.New("Mismatch between column names and column types")
	}

	if len(cNames) == 0 || len(cTypes) == 0 {
		return nil, errors.New("Column names and types must be larger than zero")
	}

	sz := len(cNames)
	cols := make([]string, sz)
	dtypes := make([]dataType, sz)

	for i, c := range cTypes {
		dtype := types.GetTypeIfExists(c)
		if dtype == "" {
			return nil, fmt.Errorf("Error: Unknown type %s encountered at index: %d", c, i)
		}
		cols[i] = c
		dtypes[i] = dtype
	}

	schema := &schema{
		Columns: cols,
		Types:   dtypes,
	}

	return schema, nil

}

// the goal of this schema is so we can decode a large array of bytes of values back into multiple objects
// So all strings will need to separated and split up somehow? RLE or escape character null idk
// I think we return *for now* a dictionary or a representation of the schema back when decoded?
// a dictionary of string -> payload {dtype, byte[]} and dtype tells us how to decode it
