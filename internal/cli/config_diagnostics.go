package cli

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/ivankrstev/pathtick/internal/app"
	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/spf13/pflag"
)

func configDecodeError(path string, data []byte, err error) error {
	decodeErr, ok := errors.AsType[*toml.DecodeError](err)
	if !ok {
		return fmt.Errorf("%s: %w", path, err)
	}
	line, column := decodeErr.Position()
	location := fmt.Sprintf("%s:%d:%d", path, line, column)
	key := decodeErr.Key()

	if _, ok := errors.AsType[*toml.StrictMissingError](err); ok {
		// In an inline table, the decoder may only report the local key.
		visitConfigEntries(data, func(parser *unstable.Parser, entry configEntry) bool {
			if len(entry.key) < len(key) || !slices.Equal(entry.key[len(entry.key)-len(key):], key) {
				return false
			}
			pos := parser.Shape(entry.keyRange).Start
			if pos.Line == line && pos.Column == column {
				key = entry.key
				return true
			}
			return false
		})
		return &configDiagnostic{
			message: fmt.Sprintf("%s: unknown setting %q", location, strings.Join(key, ".")),
			cause:   err,
		}
	}

	if len(key) > 0 {
		var message string
		visitConfigEntries(data, func(_ *unstable.Parser, entry configEntry) bool {
			if len(entry.key) < len(key) || !slices.Equal(entry.key[:len(key)], key) {
				return false
			}
			message = configTypeMismatch(entry)
			return message != ""
		})
		if message != "" {
			return &configDiagnostic{message: location + ": " + message, cause: err}
		}
	}

	return fmt.Errorf("%s: %w", location, decodeErr)
}

func parseConfigChoice(path string, data []byte, table, key string, option pflag.Value) error {
	raw := option.String()
	err := option.Set(raw)
	if err == nil {
		return nil
	}

	location := configValueLocation(path, data, table, key)
	if location == "" {
		location = path
	}
	return &configDiagnostic{
		message: fmt.Sprintf("%s: %s.%s must be one of %s (got %q)",
			location, table, key, strings.ReplaceAll(option.Type(), "|", ", "), raw),
		cause: err,
	}
}

func configValueLocation(path string, data []byte, table, key string) string {
	var location string
	visitConfigEntries(data, func(parser *unstable.Parser, entry configEntry) bool {
		if len(entry.key) == 2 && strings.EqualFold(entry.key[0], table) &&
			strings.EqualFold(entry.key[1], key) && entry.value.Raw.Length > 0 {
			pos := parser.Shape(entry.value.Raw).Start
			location = fmt.Sprintf("%s:%d:%d", path, pos.Line, pos.Column)
		}
		return false
	})
	return location
}

type configDiagnostic struct {
	message string
	cause   error
}

func (e *configDiagnostic) Error() string { return e.message }
func (e *configDiagnostic) Unwrap() error { return e.cause }

func configTypeMismatch(entry configEntry) string {
	fieldType := configFieldType(entry.key)
	if fieldType == nil {
		return ""
	}

	value := entry.value
	var expected string
	switch fieldType.Kind() {
	case reflect.Bool:
		if value.Kind != unstable.Bool {
			expected = "be true or false"
		}
	case reflect.Int:
		if value.Kind != unstable.Integer {
			expected = "be an integer"
		}
	case reflect.String:
		if value.Kind != unstable.String {
			expected = "be a quoted string"
		}
	case reflect.Struct:
		if value.Kind != unstable.Table && value.Kind != unstable.InlineTable {
			expected = "be a table"
		}
	case reflect.Slice:
		if value.Kind != unstable.Array {
			expected = "be an array of strings"
			break
		}
		for items := value.Children(); items.Next(); {
			if item := items.Node(); item.Kind != unstable.String {
				expected = "contain only strings"
				value = item
				break
			}
		}
	}
	if expected == "" {
		return ""
	}
	return fmt.Sprintf("%s must %s (got %s)", strings.Join(entry.key, "."), expected, describeConfigValue(value))
}

func configFieldType(key []string) reflect.Type {
	typ := reflect.TypeFor[app.Options]()
	for _, part := range key {
		if typ.Kind() != reflect.Struct {
			return nil
		}
		var next reflect.Type
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			tag := field.Tag.Get("toml")
			if tag != "-" && strings.EqualFold(tag, part) {
				next = field.Type
				break
			}
		}
		if next == nil {
			return nil
		}
		typ = next
	}
	return typ
}

func describeConfigValue(node *unstable.Node) string {
	switch node.Kind {
	case unstable.String:
		return fmt.Sprintf("%q", node.Data)
	case unstable.Array:
		return "an array"
	case unstable.Table, unstable.InlineTable:
		return "a table"
	case unstable.ArrayTable:
		return "an array of tables"
	default:
		return string(node.Data)
	}
}

type configEntry struct {
	key      toml.Key
	value    *unstable.Node
	keyRange unstable.Range
}

// Inspect the parsed source for diagnostic locations. The decoder remains
// responsible for accepting values and applying settings.
func visitConfigEntries(data []byte, visit func(*unstable.Parser, configEntry) bool) {
	var parser unstable.Parser
	parser.Reset(data)
	var table toml.Key
	for parser.NextExpression() {
		expr := parser.Expression()
		switch expr.Kind {
		case unstable.Table, unstable.ArrayTable:
			entry := configSourceEntry(nil, expr)
			table = entry.key
			if visit(&parser, entry) {
				return
			}
		case unstable.KeyValue:
			if visitConfigEntry(&parser, configSourceEntry(table, expr), visit) {
				return
			}
		}
	}
}

func visitConfigEntry(parser *unstable.Parser, entry configEntry, visit func(*unstable.Parser, configEntry) bool) bool {
	if visit(parser, entry) {
		return true
	}
	if entry.value.Kind == unstable.InlineTable {
		for children := entry.value.Children(); children.Next(); {
			child := configSourceEntry(entry.key, children.Node())
			if visitConfigEntry(parser, child, visit) {
				return true
			}
		}
	}
	return false
}

func configSourceEntry(table toml.Key, expr *unstable.Node) configEntry {
	it := expr.Key()
	it.Next()
	keyRange := it.Node().Raw
	key := slices.Clone(table)
	key = append(key, string(it.Node().Data))
	for it.Next() {
		key = append(key, string(it.Node().Data))
	}

	value := expr
	if expr.Kind == unstable.KeyValue {
		value = expr.Value()
	}
	return configEntry{key: key, value: value, keyRange: keyRange}
}
