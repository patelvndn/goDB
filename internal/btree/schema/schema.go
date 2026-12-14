package schema

import (
	"errors"
	"fmt"

	"github.com/patelvndn/goDB/internal/btree/schema/types"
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
