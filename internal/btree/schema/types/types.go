package types

type DataType string

type strHolder struct {
	str    string
	length int
}
type str strHolder

// do we want subtypes ?
const (
	STRING DataType = "string"
	INT    DataType = "int"
	DATE   DataType = "date"
	BOOL   DataType = "bool"
)

const (
	STRING_BYTE = iota
	INT_BYTE
	DATE_BYTE
	BOOL_BYTE
)

var encodingMap = map[int64]DataType{
	STRING_BYTE: STRING,
	INT_BYTE:    INT,
	DATE_BYTE:   DATE,
	BOOL_BYTE:   BOOL,
}

var allDataTypes = map[string]DataType{
	"string": STRING,
	"int":    INT,
	"date":   DATE,
	"bool":   BOOL,
}

func GetTypeIfExists(s string) DataType {
	dtype, ok := allDataTypes[s]
	if ok {
		return dtype
	}
	return ""
}
