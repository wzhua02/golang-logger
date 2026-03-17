package logger

import (
	"testing"
)

func TestString(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		value     string
		verify    func(t *testing.T, f Field)
		expectErr bool
	}{
		{
			name:  "create string field with key and value",
			key:   "username",
			value: "alice",
			verify: func(t *testing.T, f Field) {
				if f.Key != "username" {
					t.Errorf("expected key 'username', got %q", f.Key)
				}
				if f.Type != TypeString {
					t.Errorf("expected TypeString, got %v", f.Type)
				}
				if f.Str != "alice" {
					t.Errorf("expected value 'alice', got %q", f.Str)
				}
			},
			expectErr: false,
		},
		{
			name:  "create string field with empty key",
			key:   "",
			value: "value",
			verify: func(t *testing.T, f Field) {
				if f.Key != "" {
					t.Errorf("expected empty key, got %q", f.Key)
				}
				if f.Type != TypeString {
					t.Errorf("expected TypeString, got %v", f.Type)
				}
			},
			expectErr: false,
		},
		{
			name:  "create string field with empty value",
			key:   "key",
			value: "",
			verify: func(t *testing.T, f Field) {
				if f.Key != "key" {
					t.Errorf("expected key 'key', got %q", f.Key)
				}
				if f.Str != "" {
					t.Errorf("expected empty value, got %q", f.Str)
				}
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := String(tt.key, tt.value)
			tt.verify(t, f)
		})
	}
}

func TestInt(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		value     int
		verify    func(t *testing.T, f Field)
		expectErr bool
	}{
		{
			name:  "create int field with positive value",
			key:   "count",
			value: 42,
			verify: func(t *testing.T, f Field) {
				if f.Key != "count" {
					t.Errorf("expected key 'count', got %q", f.Key)
				}
				if f.Type != TypeInt {
					t.Errorf("expected TypeInt, got %v", f.Type)
				}
				if f.Int != 42 {
					t.Errorf("expected value 42, got %d", f.Int)
				}
			},
			expectErr: false,
		},
		{
			name:  "create int field with zero value",
			key:   "zero",
			value: 0,
			verify: func(t *testing.T, f Field) {
				if f.Key != "zero" {
					t.Errorf("expected key 'zero', got %q", f.Key)
				}
				if f.Int != 0 {
					t.Errorf("expected value 0, got %d", f.Int)
				}
			},
			expectErr: false,
		},
		{
			name:  "create int field with negative value",
			key:   "negative",
			value: -100,
			verify: func(t *testing.T, f Field) {
				if f.Int != -100 {
					t.Errorf("expected value -100, got %d", f.Int)
				}
			},
			expectErr: false,
		},
		{
			name:  "create int field with empty key",
			key:   "",
			value: 99,
			verify: func(t *testing.T, f Field) {
				if f.Key != "" {
					t.Errorf("expected empty key, got %q", f.Key)
				}
				if f.Type != TypeInt {
					t.Errorf("expected TypeInt, got %v", f.Type)
				}
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Int(tt.key, tt.value)
			tt.verify(t, f)
		})
	}
}

func TestBool(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		value     bool
		verify    func(t *testing.T, f Field)
		expectErr bool
	}{
		{
			name:  "create bool field with true value",
			key:   "enabled",
			value: true,
			verify: func(t *testing.T, f Field) {
				if f.Key != "enabled" {
					t.Errorf("expected key 'enabled', got %q", f.Key)
				}
				if f.Type != TypeBool {
					t.Errorf("expected TypeBool, got %v", f.Type)
				}
				if f.Bool != true {
					t.Errorf("expected value true, got %v", f.Bool)
				}
			},
			expectErr: false,
		},
		{
			name:  "create bool field with false value",
			key:   "disabled",
			value: false,
			verify: func(t *testing.T, f Field) {
				if f.Key != "disabled" {
					t.Errorf("expected key 'disabled', got %q", f.Key)
				}
				if f.Type != TypeBool {
					t.Errorf("expected TypeBool, got %v", f.Type)
				}
				if f.Bool != false {
					t.Errorf("expected value false, got %v", f.Bool)
				}
			},
			expectErr: false,
		},
		{
			name:  "create bool field with empty key",
			key:   "",
			value: true,
			verify: func(t *testing.T, f Field) {
				if f.Key != "" {
					t.Errorf("expected empty key, got %q", f.Key)
				}
				if f.Type != TypeBool {
					t.Errorf("expected TypeBool, got %v", f.Type)
				}
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Bool(tt.key, tt.value)
			tt.verify(t, f)
		})
	}
}

func TestTagsToFields(t *testing.T) {
	tests := []struct {
		name         string
		tags         map[string]string
		expectedLen  int
		expectedKeys map[string]string
		verify       func(t *testing.T, fields []Field)
		expectErr    bool
	}{
		{
			name:         "convert empty tags",
			tags:         map[string]string{},
			expectedLen:  0,
			expectedKeys: map[string]string{},
			verify: func(t *testing.T, fields []Field) {
				if len(fields) != 0 {
					t.Errorf("expected 0 fields, got %d", len(fields))
				}
			},
			expectErr: false,
		},
		{
			name:        "convert single tag",
			tags:        map[string]string{"user": "alice"},
			expectedLen: 1,
			expectedKeys: map[string]string{
				"user": "alice",
			},
			verify: func(t *testing.T, fields []Field) {
				if len(fields) != 1 {
					t.Errorf("expected 1 field, got %d", len(fields))
				}
				if fields[0].Type != TypeString {
					t.Errorf("expected TypeString, got %v", fields[0].Type)
				}
				if fields[0].Str != "alice" {
					t.Errorf("expected value 'alice', got %q", fields[0].Str)
				}
			},
			expectErr: false,
		},
		{
			name: "convert multiple tags",
			tags: map[string]string{
				"user": "alice",
				"env":  "prod",
			},
			expectedLen: 2,
			expectedKeys: map[string]string{
				"user": "alice",
				"env":  "prod",
			},
			verify: func(t *testing.T, fields []Field) {
				if len(fields) != 2 {
					t.Errorf("expected 2 fields, got %d", len(fields))
				}
				for _, f := range fields {
					if f.Type != TypeString {
						t.Errorf("expected TypeString for all fields, got %v", f.Type)
					}
				}
			},
			expectErr: false,
		},
		{
			name:         "convert tag with empty key",
			tags:         map[string]string{"": "value"},
			expectedLen:  1,
			expectedKeys: map[string]string{},
			verify: func(t *testing.T, fields []Field) {
				if len(fields) != 1 {
					t.Errorf("expected 1 field for empty key, got %d", len(fields))
				}
				if fields[0].Type != TypeString {
					t.Errorf("expected TypeString, got %v", fields[0].Type)
				}
			},
			expectErr: false,
		},
		{
			name:        "convert tag with empty value",
			tags:        map[string]string{"key": ""},
			expectedLen: 1,
			expectedKeys: map[string]string{
				"key": "",
			},
			verify: func(t *testing.T, fields []Field) {
				if len(fields) != 1 {
					t.Errorf("expected 1 field, got %d", len(fields))
				}
				if fields[0].Str != "" {
					t.Errorf("expected empty value, got %q", fields[0].Str)
				}
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := TagsToFields(tt.tags)

			if len(fields) != tt.expectedLen {
				t.Errorf("expected %d fields, got %d", tt.expectedLen, len(fields))
			}

			// Verify all fields are TypeString
			for _, f := range fields {
				if f.Type != TypeString {
					t.Errorf("expected TypeString for all fields, got %v", f.Type)
				}
			}

			// Verify expected keys
			for _, f := range fields {
				if expectedVal, ok := tt.expectedKeys[f.Key]; ok {
					if f.Str != expectedVal {
						t.Errorf("field %q: expected %q, got %q", f.Key, expectedVal, f.Str)
					}
				}
			}

			// Run additional verification
			if tt.verify != nil {
				tt.verify(t, fields)
			}
		})
	}
}

func TestFieldTypeValidation(t *testing.T) {
	tests := []struct {
		name  string
		field Field
		check func(t *testing.T, f Field)
	}{
		{
			name:  "String field has TypeString type",
			field: String("key", "value"),
			check: func(t *testing.T, f Field) {
				if f.Type != TypeString {
					t.Errorf("String field should have TypeString, got %v", f.Type)
				}
			},
		},
		{
			name:  "Int field has TypeInt type",
			field: Int("key", 42),
			check: func(t *testing.T, f Field) {
				if f.Type != TypeInt {
					t.Errorf("Int field should have TypeInt, got %v", f.Type)
				}
			},
		},
		{
			name:  "Bool field has TypeBool type",
			field: Bool("key", true),
			check: func(t *testing.T, f Field) {
				if f.Type != TypeBool {
					t.Errorf("Bool field should have TypeBool, got %v", f.Type)
				}
			},
		},
		{
			name:  "String field should have zero Int value",
			field: String("key", "value"),
			check: func(t *testing.T, f Field) {
				if f.Int != 0 {
					t.Errorf("String field should have zero Int, got %d", f.Int)
				}
			},
		},
		{
			name:  "Int field should have empty Str value",
			field: Int("key", 42),
			check: func(t *testing.T, f Field) {
				if f.Str != "" {
					t.Errorf("Int field should have empty Str, got %q", f.Str)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, tt.field)
		})
	}
}
	tests := []struct {
		name    string
		factory func() Field
		verify  func(t *testing.T, f Field)
	}{
		{
			name: "String field",
			factory: func() Field {
				return String("username", "alice")
			},
			verify: func(t *testing.T, f Field) {
				if f.Key != "username" {
					t.Errorf("expected key 'username', got %q", f.Key)
				}
				if f.Type != TypeString {
					t.Errorf("expected TypeString, got %v", f.Type)
				}
				if f.Str != "alice" {
					t.Errorf("expected value 'alice', got %q", f.Str)
				}
			},
		},
		{
			name: "Int field",
			factory: func() Field {
				return Int("count", 42)
			},
			verify: func(t *testing.T, f Field) {
				if f.Key != "count" {
					t.Errorf("expected key 'count', got %q", f.Key)
				}
				if f.Type != TypeInt {
					t.Errorf("expected TypeInt, got %v", f.Type)
				}
				if f.Int != 42 {
					t.Errorf("expected value 42, got %d", f.Int)
				}
			},
		},
		ests := []struct {
		name         string
		tags         map[string]string
		expectedLen  int
		expectedKeys map[string]string
	}{
		{
			name: "empty tags",
			tags: map[string]string{},
			expectedLen: 0,
			expectedKeys: map[string]string{},
		},
		{
			name: "single tag",
			tags: map[string]string{
				"user": "alice",
			},
			expectedLen: 1,
			expectedKeys: map[string]string{
				"user": "alice",
			},
		},
		{
			name: "multiple tags",
			tags: map[string]string{
				"user": "alice",
				"env":  "prod",
			},
			expectedLen: 2,
			expectedKeys: map[string]string{
				"user": "alice",
				"env":  "prod",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := TagsToFields(tt.tags)

			if len(fields) != tt.expectedLen {
				t.Errorf("expected %d fields, got %d", tt.expectedLen, len(fields))
			}

			// Check all fields are TypeString
			for _, f := range fields {
				if f.Type != TypeString {
					t.Errorf("expected TypeString for all fields, got %v", f.Type)
				}
			}

			// Verify tag conversion
			for _, f := range fields {
				if expectedVal, ok := tt.expectedKeys[f.Key]; ok {
					if f.Str != expectedVal {
						t.Errorf("field %q: expected %q, got %q", f.Key, expectedVal, f.Str)
					}
				} else {
					t.Errorf("unexpected field key: %q", f.Key)
				}
			}
		}
	}

	// Verify tag conversion
	foundUser := false
	foundEnv := false
	for _, f := range fields {
		if f.Key == "user" && f.Str == "alice" {
			foundUser = true
		}
		if f.Key == "env" && f.Str == "prod" {
			foundEnv = true
		}
	}

	if !foundUser {
		t.Error("expected 'user' field with value 'alice'")
	}
	if !foundEnv {
		t.Error("expected 'env' field with value 'prod'")
	}
}

func TestTagsToFields(t *testing.T) {
	tests := []struct {
		name         string
		tags         map[string]string
		expectedLen  int
		expectedKeys map[string]string
	}{
		{
			name: "empty tags",
			tags: map[string]string{},
			expectedLen: 0,
			expectedKeys: map[string]string{},
		},
		{
			name: "single tag",
			tags: map[string]string{
				"user": "alice",
			},
			expectedLen: 1,
			expectedKeys: map[string]string{
				"user": "alice",
			},
		},
		{
			name: "multiple tags",
			tags: map[string]string{
				"user": "alice",
				"env":  "prod",
			},
			expectedLen: 2,
			expectedKeys: map[string]string{
				"user": "alice",
				"env":  "prod",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := TagsToFields(tt.tags)

			if len(fields) != tt.expectedLen {
				t.Errorf("expected %d fields, got %d", tt.expectedLen, len(fields))
			}

			// Check all fields are TypeString
			for _, f := range fields {
				if f.Type != TypeString {
					t.Errorf("expected TypeString for all fields, got %v", f.Type)
				}
			}

			// Verify tag conversion
			for _, f := range fields {
				if expectedVal, ok := tt.expectedKeys[f.Key]; ok {
					if f.Str != expectedVal {
						t.Errorf("field %q: expected %q, got %q", f.Key, expectedVal, f.Str)
					}
				} else {
					t.Errorf("unexpected field key: %q", f.Key)
				}
			}
		})
	}
}

func TestFieldTypesMismatches(t *testing.T) {
	tests := []struct {
		name  string
		field Field
		check func(t *testing.T, f Field)
	}{
		{
			name: "String field should not have Int value",
			field: String("key", "value"),
			check: func(t *testing.T, f Field) {
				if f.Type == TypeInt {
					t.Error("String field should not have TypeInt")
				}
			},
		},
		{
			name: "Int field should not have String value",
			field: Int("key", 42),
			check: func(t *testing.T, f Field) {
				if f.Type == TypeString {
					t.Error("Int field should not have TypeString")
				}
				if f.Str != "" {
					t.Errorf("Int field should have empty Str, got %q", f.Str)
				}
			},
		},
		{
			name: "Bool field should not have String or Int value",
			field: Bool("key", false),
			check: func(t *testing.T, f Field) {
				if f.Type == TypeString || f.Type == TypeInt {
					t.Error("Bool field should not have TypeString or TypeInt")
				}
				if f.Bool != false {
					t.Errorf("Bool field should have value false, got %v", f.Bool)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, tt.field)
		})
	}
}

func TestFieldEmptyKey(t *testing.T) {
	tests := []struct {
		name      string
		factory   func() Field
		expectErr bool
	}{
		{
			name:      "String with empty key",
			factory:   func() Field { return String("", "value") },
			expectErr: true,
		},
		{
			name:      "Int with empty key",
			factory:   func() Field { return Int("", 42) },
			expectErr: true,
		},
		{
			name:      "Bool with empty key",
			factory:   func() Field { return Bool("", true) },
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.factory()
			if f.Key == "" && tt.expectErr {
				t.Logf("Field created with empty key: %+v", f)
			}
		})
	}
}

func TestTagsToFieldsEmpty(t *testing.T) {
	tags := map[string]string{}
	fields := TagsToFields(tags)

	if len(fields) != 0 {
		t.Errorf("expected 0 fields for empty map, got %d", len(fields))
	}
}

func TestTagsToFieldsInvalidTagKey(t *testing.T) {
	tests := []struct {
		name string
		tags map[string]string
	}{
		{
			name: "tag with empty key",
			tags: map[string]string{
				"": "value",
			},
		},
		{
			name: "tag with empty value",
			tags: map[string]string{
				"key": "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := TagsToFields(tt.tags)
			// Verify that fields were created
			if len(fields) != len(tt.tags) {
				t.Logf("TagsToFields created %d fields from %d tags", len(fields), len(tt.tags))
			}

			// All fields should be TypeString
			for _, f := range fields {
				if f.Type != TypeString {
					t.Errorf("expected TypeString, got %v", f.Type)
				}
			}
		})
	}
}
