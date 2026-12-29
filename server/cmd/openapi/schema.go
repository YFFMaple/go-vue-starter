package main

import (
	"reflect"
	"strings"
	"time"
)

type object = map[string]any

func str() object              { return object{"type": "string"} }
func text(max int) object      { return object{"type": "string", "minLength": 1, "maxLength": max} }
func array(item object) object { return object{"type": "array", "items": item} }
func fields(props object, required ...string) object {
	s := object{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}
func ref(name string) object { return object{"$ref": "#/components/schemas/" + name} }
func id() object             { return object{"type": "string", "pattern": "^[1-9][0-9]*$"} }
func version() object        { return object{"type": "integer", "minimum": 1, "maximum": 4294967295} }
func settingCode() object {
	return object{"type": "string", "maxLength": 64, "pattern": "^[a-z][a-z0-9]*([._-][a-z0-9]+)*$"}
}
func binary() object   { return object{"type": "string", "format": "binary"} }
func nullData() object { return object{"type": "object", "nullable": true, "enum": []any{nil}} }

// Keep JSON field names, embedded projections and recursive trees aligned with the server models.
type schemas map[string]any

func (s schemas) schema(t reflect.Type) object {
	if t == reflect.TypeFor[time.Time]() {
		return object{"type": "string", "format": "date-time"}
	}
	switch t.Kind() {
	case reflect.Pointer:
		return s.schema(t.Elem())
	case reflect.Slice:
		return array(s.schema(t.Elem()))
	case reflect.Bool:
		return object{"type": "boolean"}
	case reflect.String:
		return str()
	case reflect.Int, reflect.Int64, reflect.Uint, reflect.Uint32, reflect.Uint64:
		return object{"type": "integer"}
	case reflect.Struct:
		name, _, generic := strings.Cut(t.Name(), "[")
		if generic {
			records, _ := t.FieldByName("Records")
			name = records.Type.Elem().Name() + "Page"
		}
		if _, exists := s[name]; !exists {
			s[name] = nil
			props := object{}
			required := s.properties(t, props)
			s[name] = fields(props, required...)
		}
		return ref(name)
	default:
		panic("unsupported JSON type: " + t.String())
	}
}

func (s schemas) properties(t reflect.Type, props object) []string {
	var required []string
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if !f.IsExported() || name == "-" {
			continue
		}
		if name == "" && f.Anonymous {
			required = append(required, s.properties(f.Type, props)...)
			continue
		}
		if name == "" {
			name = f.Name
		}
		value := s.schema(f.Type)
		if strings.Contains(opts, "string") {
			value = object{"type": "string", "pattern": "^[0-9]+$"}
		}
		if f.Type.Kind() == reflect.Pointer {
			value["nullable"] = true
		}
		props[name] = value
		if !strings.Contains(opts, "omitempty") {
			required = append(required, name)
		}
	}
	return required
}
