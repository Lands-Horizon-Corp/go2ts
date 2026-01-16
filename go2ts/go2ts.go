// Package go2ts converts Go structs to TypeScript interface definitions.
//
// It provides an easy way to generate TypeScript interfaces from Go struct types,
// supporting nested structs, pointers, slices, maps, and JSON tags.
//
// Basic usage:
//
//	user := User{}
//	ts := go2ts.Convert(user)
//	fmt.Println(ts)
//
// For more control, use ConvertWithConfig:
//
//	config := go2ts.DefaultConfig()
//	config.MaxDepth = 1
//	ts := go2ts.ConvertWithConfig(user, config)
package go2ts

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"
)

// Config holds configuration options for TypeScript generation
type Config struct {
	MaxDepth      int  // Maximum nesting depth (default: 2)
	ExportAll     bool // Add export keyword to all interfaces
	WithComments  bool // Include validation tags as comments
	NullableTypes bool // Add | null for pointer types
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		MaxDepth:      2,
		ExportAll:     true,
		WithComments:  true,
		NullableTypes: true,
	}
}

// Converter is the main struct that holds conversion state
type Converter struct {
	config         Config
	processedTypes map[string]*interfaceInfo // Key: typeString + fieldPath
	interfaces     []*interfaceInfo
	typeStack      []string // For cycle detection
	interfaceNames map[string]bool
}

// interfaceInfo holds information about a generated TypeScript interface
type interfaceInfo struct {
	Name    string
	Content string
	Depth   int
}

// Convert converts any Go value to TypeScript definitions
// It accepts: single struct, slice of structs, or array of structs
func Convert(v interface{}) string {
	return ConvertWithConfig(v, DefaultConfig())
}

// ConvertWithConfig converts with custom configuration
func ConvertWithConfig(v interface{}, config Config) string {
	c := &Converter{
		config:         config,
		processedTypes: make(map[string]*interfaceInfo),
		interfaces:     []*interfaceInfo{},
		typeStack:      []string{},
		interfaceNames: make(map[string]bool),
	}

	// Detect the type of v and process accordingly
	typ := reflect.TypeOf(v)
	val := reflect.ValueOf(v)

	if typ == nil {
		return ""
	}

	switch typ.Kind() {
	case reflect.Slice, reflect.Array:
		// Process each element in the slice/array
		for i := 0; i < val.Len(); i++ {
			elem := val.Index(i).Interface()
			c.processValue(elem, "")
		}
	case reflect.Ptr:
		// Dereference pointer and process the value
		if !val.IsNil() {
			elem := val.Elem().Interface()
			c.processValue(elem, "")
		}
	case reflect.Struct:
		// Process single struct
		c.processValue(v, "")
	default:
		// Return empty string for non-struct types
		return ""
	}

	return c.generateOutput()
}

// processValue processes a single value (must be a struct)
func (c *Converter) processValue(v interface{}, fieldPath string) {
	typ := reflect.TypeOf(v)

	if typ.Kind() == reflect.Ptr {
		// Dereference pointer
		val := reflect.ValueOf(v)
		if val.IsNil() {
			return
		}
		v = val.Elem().Interface()
		typ = reflect.TypeOf(v)
	}

	if typ.Kind() != reflect.Struct {
		return
	}

	c.processStruct(typ, 0, getTypeName(typ), fieldPath)
}

// processStruct processes a struct type
func (c *Converter) processStruct(typ reflect.Type, depth int, name, fieldPath string) string {
	if depth > c.config.MaxDepth {
		return "any"
	}

	// Generate a unique key for this struct
	typeKey := c.generateTypeKey(typ, fieldPath)

	// Check if already processed
	if info, exists := c.processedTypes[typeKey]; exists {
		return info.Name
	}

	// Generate interface name
	interfaceName := c.generateInterfaceName(name, fieldPath)

	// Check for cycles
	for _, t := range c.typeStack {
		if t == typeKey {
			return interfaceName // Return name for circular reference
		}
	}

	// Push to stack
	c.typeStack = append(c.typeStack, typeKey)
	defer func() {
		c.typeStack = c.typeStack[:len(c.typeStack)-1]
	}()

	// Create interface info
	info := &interfaceInfo{
		Name:  interfaceName,
		Depth: depth,
	}
	c.processedTypes[typeKey] = info

	// Collect fields
	var fields []field
	seenNames := make(map[string]bool)

	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)

		// Skip unexported fields
		if !f.IsExported() {
			continue
		}

		// Handle embedded structs
		if f.Anonymous {
			embeddedType := f.Type
			if embeddedType.Kind() == reflect.Ptr {
				embeddedType = embeddedType.Elem()
			}

			if embeddedType.Kind() == reflect.Struct {
				// Flatten embedded struct fields
				for j := 0; j < embeddedType.NumField(); j++ {
					ef := embeddedType.Field(j)
					if !ef.IsExported() {
						continue
					}

					if ef.Anonymous {
						// Handle nested embedded structs
						continue
					}

					fieldInfo := c.processField(ef, depth, interfaceName, fieldPath)
					if fieldInfo != nil {
						// Check for name collision
						fieldName := fieldInfo.Name
						counter := 1
						originalName := fieldName
						for seenNames[fieldName] {
							fieldName = fmt.Sprintf("%s%d", originalName, counter)
							counter++
						}
						fieldInfo.Name = fieldName
						seenNames[fieldName] = true
						fields = append(fields, *fieldInfo)
					}
				}
			}
			continue
		}

		// Process regular field
		fieldInfo := c.processField(f, depth, interfaceName, fieldPath)
		if fieldInfo != nil {
			// Check for name collision
			fieldName := fieldInfo.Name
			counter := 1
			originalName := fieldName
			for seenNames[fieldName] {
				fieldName = fmt.Sprintf("%s%d", originalName, counter)
				counter++
			}
			fieldInfo.Name = fieldName
			seenNames[fieldName] = true
			fields = append(fields, *fieldInfo)
		}
	}

	// Generate interface content
	info.Content = c.generateInterface(interfaceName, fields)
	c.interfaces = append(c.interfaces, info)

	return interfaceName
}

// processField processes a single struct field
func (c *Converter) processField(f reflect.StructField, depth int, parentName, parentPath string) *field {
	jsonTag := f.Tag.Get("json")
	validateTag := f.Tag.Get("validate")

	// Parse JSON tag
	jsonName, omitempty := parseJSONTag(jsonTag, f.Name)
	if jsonName == "-" {
		return nil
	}

	// Get TypeScript type
	fieldPath := parentPath + "." + f.Name
	tsType := c.getTSType(f.Type, depth+1, parentName, jsonName, fieldPath)

	return &field{
		Name:     jsonName,
		TSType:   tsType.Type,
		Optional: omitempty,
		Nullable: tsType.Nullable,
		Comment:  validateTag,
	}
}

// tsTypeInfo holds TypeScript type information
type tsTypeInfo struct {
	Type     string
	Nullable bool
}

// getTSType converts Go type to TypeScript type
func (c *Converter) getTSType(typ reflect.Type, depth int, parentName, fieldName, fieldPath string) tsTypeInfo {
	nullable := false

	// Handle pointers
	if typ.Kind() == reflect.Ptr {
		nullable = true
		typ = typ.Elem()
	}

	var tsType string

	switch typ.Kind() {
	case reflect.String:
		tsType = "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		tsType = "number"
	case reflect.Bool:
		tsType = "boolean"
	case reflect.Interface:
		tsType = "any"
	case reflect.Slice, reflect.Array:
		elemInfo := c.getTSType(typ.Elem(), depth, parentName, fieldName+"Item", fieldPath+".$")
		if elemInfo.Nullable && c.config.NullableTypes {
			tsType = fmt.Sprintf("(%s | null)[]", elemInfo.Type)
		} else {
			tsType = elemInfo.Type + "[]"
		}
	case reflect.Map:
		if typ.Key().Kind() == reflect.String {
			valueInfo := c.getTSType(typ.Elem(), depth, parentName, fieldName+"Value", fieldPath+".$value")
			if valueInfo.Nullable && c.config.NullableTypes {
				tsType = fmt.Sprintf("Record<string, %s | null>", valueInfo.Type)
			} else {
				tsType = fmt.Sprintf("Record<string, %s>", valueInfo.Type)
			}
		} else {
			tsType = "Record<string, any>"
		}
	case reflect.Struct:
		// Check for time.Time
		if typ.PkgPath() == "time" && typ.Name() == "Time" {
			tsType = "string"
		} else {
			// Generate name for struct
			structName := getTypeName(typ)
			if structName == "" {
				// Anonymous struct - generate a name based on parent and field
				structName = generateAnonymousTypeName(parentName, fieldName)
			}

			if depth <= c.config.MaxDepth {
				interfaceName := c.processStruct(typ, depth, structName, fieldPath)
				tsType = interfaceName
			} else {
				tsType = "any"
			}
		}
	default:
		tsType = "any"
	}

	return tsTypeInfo{
		Type:     tsType,
		Nullable: nullable,
	}
}

// field represents a TypeScript field
type field struct {
	Name     string
	TSType   string
	Optional bool
	Nullable bool
	Comment  string
}

// generateInterface generates TypeScript interface code
func (c *Converter) generateInterface(name string, fields []field) string {
	var builder strings.Builder

	if c.config.ExportAll {
		builder.WriteString("export ")
	}
	builder.WriteString(fmt.Sprintf("interface %s {\n", name))

	for i, f := range fields {
		fieldName := f.Name
		if f.Optional {
			fieldName += "?"
		}

		fieldType := f.TSType
		if f.Nullable && c.config.NullableTypes && fieldType != "any" && !strings.Contains(fieldType, "|") {
			fieldType += " | null"
		}

		builder.WriteString(fmt.Sprintf("  %s: %s", fieldName, fieldType))

		if c.config.WithComments && f.Comment != "" {
			builder.WriteString(fmt.Sprintf(" // %s", f.Comment))
		}

		if i < len(fields)-1 {
			builder.WriteString("\n")
		}
	}

	builder.WriteString("\n}")
	return builder.String()
}

// generateOutput generates the final TypeScript output
func (c *Converter) generateOutput() string {
	if len(c.interfaces) == 0 {
		return ""
	}

	// Sort by depth (shallow first)
	interfacesByDepth := make(map[int][]*interfaceInfo)
	maxDepth := 0

	for _, iface := range c.interfaces {
		depth := iface.Depth
		interfacesByDepth[depth] = append(interfacesByDepth[depth], iface)
		if depth > maxDepth {
			maxDepth = depth
		}
	}

	var output strings.Builder
	first := true

	for depth := 0; depth <= maxDepth; depth++ {
		if interfaces, exists := interfacesByDepth[depth]; exists {
			for i, iface := range interfaces {
				if !first {
					output.WriteString("\n\n")
				}
				first = false
				output.WriteString(iface.Content)

				if i < len(interfaces)-1 {
					output.WriteString("\n")
				}
			}
		}
	}

	return output.String()
}

// generateTypeKey generates a unique key for a type
func (c *Converter) generateTypeKey(typ reflect.Type, fieldPath string) string {
	if typ.Name() != "" {
		return typ.String() + ":" + fieldPath
	}
	// For anonymous types, use the field path
	return fieldPath
}

// generateInterfaceName generates a unique interface name
func (c *Converter) generateInterfaceName(baseName, fieldPath string) string {
	if baseName == "" {
		// Generate from field path
		parts := strings.Split(fieldPath, ".")
		if len(parts) > 1 {
			baseName = parts[len(parts)-1]
		} else {
			baseName = "Anonymous"
		}
	}

	name := strings.Title(toCamelCase(baseName))
	counter := 1
	uniqueName := name

	for c.interfaceNames[uniqueName] {
		uniqueName = fmt.Sprintf("%s%d", name, counter)
		counter++
	}

	c.interfaceNames[uniqueName] = true
	return uniqueName
}

// generateAnonymousTypeName generates a name for an anonymous struct
func generateAnonymousTypeName(parentName, fieldName string) string {
	if parentName == "" {
		return strings.Title(toCamelCase(fieldName))
	}
	return parentName + strings.Title(toCamelCase(fieldName))
}

// Helper functions
func parseJSONTag(tag, fieldName string) (string, bool) {
	if tag == "" {
		return toCamelCase(fieldName), false
	}

	parts := strings.Split(tag, ",")
	name := parts[0]
	omitempty := false

	if name == "" {
		name = toCamelCase(fieldName)
	}

	for _, part := range parts[1:] {
		if part == "omitempty" {
			omitempty = true
			break
		}
	}

	return name, omitempty
}

func getTypeName(typ reflect.Type) string {
	return typ.Name()
}

func toCamelCase(s string) string {
	if s == "" {
		return s
	}

	runes := []rune(s)
	if len(runes) > 0 && unicode.IsUpper(runes[0]) {
		runes[0] = unicode.ToLower(runes[0])
	}
	return string(runes)
}

// Backward compatibility functions
func ConvertToTypeScript(v interface{}) string {
	return Convert(v)
}

func ConvertToTypeScriptWithConfig(v interface{}, config Config) string {
	return ConvertWithConfig(v, config)
}

func ConvertToTypeScriptArray(structs []interface{}) []string {
	results := make([]string, len(structs))
	for i, s := range structs {
		results[i] = Convert(s)
	}
	return results
}
