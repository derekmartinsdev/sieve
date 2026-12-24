package codegen

import (
	"fmt"
	"strings"

	"github.com/derekmartinsdev/sieve/ast"
)

type Diagnostic struct {
	Severity   string
	Code       string
	Line       int
	Column     int
	Message    string
	Hint       string
	Source     string
	SourceText string
}

func (d Diagnostic) String() string {
	source := d.Source
	if source == "" {
		source = "example.transform.sieve"
	}
	line := d.Line
	if line < 1 {
		line = 1
	}
	column := d.Column
	if column < 1 {
		column = 1
	}
	header := fmt.Sprintf("%s[%s]: %s", d.Severity, d.Code, d.Message)
	location := fmt.Sprintf(" --> %s:%d:%d", source, line, column)
	result := header + "\n" + location
	if d.SourceText != "" {
		lines := strings.Split(d.SourceText, "\n")
		if line <= len(lines) {
			sourceLine := lines[line-1]
			caretLength := len(sourceLine) - column + 1
			if caretLength < 1 {
				caretLength = 1
			}
			if caretLength > 8 {
				caretLength = 8
			}
			result += fmt.Sprintf("\n  |\n%d | %s\n  | %s%s",
				line,
				sourceLine,
				strings.Repeat(" ", column-1),
				strings.Repeat("^", caretLength),
			)
		}
	}
	if d.Hint != "" {
		result += "\n  |\n  | hint: " + d.Hint
	}
	return result
}

type semanticField struct {
	Field *ast.FieldDef
	Type  string
	Alias string
}

func ValidateProgram(prog *ast.Program) []Diagnostic {
	diagnostics := []Diagnostic{}
	sourcePath := ""
	if prog != nil {
		sourcePath = prog.SourcePath
	}

	for _, stmt := range prog.Statements {
		section, ok := stmt.(*ast.Section)
		if !ok {
			continue
		}

		available := map[string]semanticField{}
		future := map[string]bool{}

		var allFields []*ast.FieldDef
		for _, extract := range section.Extracts {
			if extract.JsonSelect != nil {
				allFields = append(allFields, extract.JsonSelect.Fields...)
			}
			if extract.JsonExtract != nil {
				allFields = append(allFields, extract.JsonExtract.Fields...)
			}
			if extract.Explode != nil {
				allFields = append(allFields, extract.Explode.Fields...)
			}
		}

		for _, field := range allFields {
			for _, name := range fieldNames(field) {
				future[name] = true
			}
		}

		for _, field := range allFields {
			fieldAlias := fieldAliasName(field)

			if field.ComputedExpr == nil {
				effectiveType := field.DataType
				for _, step := range field.PreTransforms {
					if step.Type == "cast" && len(step.Args) > 0 {
						castType := strings.Join(step.Args, "")
						if equalTypes(effectiveType, castType) {
							diagnostics = append(diagnostics, Diagnostic{
								Severity: "warning",
								Code:     "W202",
								Line:     field.Line,
								Column:   field.Column,
								Message:  fmt.Sprintf("cast is redundant on field `%s`", fieldAlias),
								Hint:     fmt.Sprintf("remove `| cast %s`", castType),
								Source:   sourcePath,
							})
						}
						effectiveType = castType
					}
				}

				bindFieldNames(available, field, effectiveType)
				delete(future, fieldAlias)
				continue
			}

			for _, name := range []string{fieldAlias} {
				if _, exists := available[name]; exists {
					diagnostics = append(diagnostics, duplicateAliasDiagnostic(field, sourcePath))
					break
				}
			}

			if field.DataType != "" && !validDataType(field.DataType) {
				diagnostics = append(diagnostics, Diagnostic{
					Severity: "error",
					Code:     "E108",
					Line:     field.Line,
					Column:   field.Column,
					Message:  fmt.Sprintf("invalid derived result type `%s`", field.DataType),
					Hint:     "use a supported type such as string, bigint, or decimal(18,2)",
					Source:   sourcePath,
				})
			}

			left := resolveOperand(field.ComputedExpr.Left, available, future, field.ComputedExpr, sourcePath)
			right := resolveOperand(field.ComputedExpr.Right, available, future, field.ComputedExpr, sourcePath)
			diagnostics = append(diagnostics, left.diagnostics...)
			diagnostics = append(diagnostics, right.diagnostics...)

			if left.field != nil && right.field != nil && incompatibleTypes(left.field.Type, right.field.Type) {
				diagnostics = append(diagnostics, Diagnostic{
					Severity: "warning",
					Code:     "W201",
					Line:     field.ComputedExpr.Line,
					Column:   field.ComputedExpr.Column,
					Message:  "derived expression uses incompatible source types",
					Hint:     fmt.Sprintf("cast both operands before the `%s` operation", field.ComputedExpr.Operator),
					Source:   sourcePath,
				})
			}

			bindFieldNames(available, field, field.DataType)
			delete(future, fieldAlias)
		}
	}
	for i := range diagnostics {
		diagnostics[i].SourceText = prog.SourceText
	}
	return diagnostics
}

type operandResolution struct {
	field       *semanticField
	diagnostics []Diagnostic
}

func resolveOperand(name string, available map[string]semanticField, future map[string]bool, expr *ast.BinaryExpr, sourcePath string) operandResolution {
	if field, ok := available[name]; ok {
		return operandResolution{field: &field}
	}

	lastPart := name
	if dot := strings.LastIndex(name, "."); dot >= 0 {
		lastPart = name[dot+1:]
	}
	if field, ok := available[lastPart]; ok {
		return operandResolution{field: &field}
	}

	if future[name] || future[lastPart] {
		return operandResolution{diagnostics: []Diagnostic{{
			Severity: "error",
			Code:     "E107",
			Line:     expr.Line,
			Column:   expr.Column,
			Message:  fmt.Sprintf("derived expression uses field `%s` defined later", name),
			Hint:     "move the field extraction before the derived expression",
			Source:   sourcePath,
		}}}
	}

	return operandResolution{diagnostics: []Diagnostic{{
		Severity: "error",
		Code:     "E105",
		Line:     expr.Line,
		Column:   expr.Column,
		Message:  "field used in a derived expression was not extracted",
		Hint:     fmt.Sprintf("extract it before the expression:\n  |       %s %s decimal(18,4)", name, name),
		Source:   sourcePath,
	}}}
}

func duplicateAliasDiagnostic(field *ast.FieldDef, sourcePath string) Diagnostic {
	alias := fieldAliasName(field)
	return Diagnostic{
		Severity: "error",
		Code:     "E106",
		Line:     field.Line,
		Column:   field.Column,
		Message:  fmt.Sprintf("derived field alias `%s` duplicates an existing field", alias),
		Hint:     "choose a unique alias",
		Source:   sourcePath,
	}
}

func fieldAliasName(field *ast.FieldDef) string {
	if field.Alias != "" {
		return field.Alias
	}
	if field.Name != "" {
		return field.Name
	}
	if dot := strings.LastIndex(field.Source, "."); dot >= 0 {
		return field.Source[dot+1:]
	}
	return field.Source
}

func fieldNames(field *ast.FieldDef) []string {
	names := []string{}
	alias := fieldAliasName(field)
	if alias != "" {
		names = append(names, alias)
	}
	if field.Name != "" && field.Name != alias {
		names = append(names, field.Name)
	}
	if field.Source != "" {
		names = append(names, field.Source)
		if dot := strings.LastIndex(field.Source, "."); dot >= 0 {
			names = append(names, field.Source[dot+1:])
		}
	}
	return uniqueStrings(names)
}

func bindFieldNames(available map[string]semanticField, field *ast.FieldDef, fieldType string) {
	fieldAlias := fieldAliasName(field)
	value := semanticField{Field: field, Type: fieldType, Alias: fieldAlias}
	for _, name := range fieldNames(field) {
		available[name] = value
	}
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func equalTypes(left, right string) bool {
	return strings.TrimSpace(left) == strings.TrimSpace(right)
}

func validDataType(dataType string) bool {
	dataType = strings.TrimSpace(dataType)
	switch dataType {
	case "string", "bigint", "int", "float":
		return true
	}
	if strings.HasPrefix(dataType, "decimal(") && strings.HasSuffix(dataType, ")") {
		inside := strings.TrimSuffix(strings.TrimPrefix(dataType, "decimal("), ")")
		parts := strings.Split(inside, ",")
		if len(parts) != 2 {
			return false
		}
		var precision, scale int
		if _, err := fmt.Sscanf(parts[0], "%d", &precision); err != nil {
			return false
		}
		if _, err := fmt.Sscanf(parts[1], "%d", &scale); err != nil {
			return false
		}
		return precision > 0 && scale >= 0 && scale <= precision
	}
	return false
}

func incompatibleTypes(left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" {
		return false
	}

	numeric := func(value string) bool {
		return value == "bigint" || value == "int" || value == "float" ||
			strings.HasPrefix(value, "decimal(")
	}
	if left == "string" || right == "string" {
		return true
	}
	return numeric(left) != numeric(right)
}
