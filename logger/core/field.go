package logger

// FieldType represents the type of a structured field
type FieldType int

const (
	TypeString FieldType = iota
	TypeInt
	TypeBool
)

// Field represents a typed structured logging field
type Field struct {
	Key  string
	Type FieldType
	Str  string
	Int  int64
	Bool bool
}

// String creates a string field
func String(key, val string) Field {
	return Field{Key: key, Type: TypeString, Str: val}
}

// Int creates an int field
func Int(key string, val int) Field {
	return Field{Key: key, Type: TypeInt, Int: int64(val)}
}

// Bool creates a bool field
func Bool(key string, val bool) Field {
	return Field{Key: key, Type: TypeBool, Bool: val}
}

// TagsToFields converts a map of string tags to typed fields
func TagsToFields(tags map[string]string) []Field {
	fields := make([]Field, 0, len(tags))
	for k, v := range tags {
		fields = append(fields, Field{Key: k, Type: TypeString, Str: v})
	}
	return fields
}
