package codegen

import (
	"fmt"
	"io"
	"strings"

	"github.com/derekmartinsdev/sieve/ast"
)

func schemaForFields(fields []*ast.FieldDef) string {
	var members []string
	for _, f := range fields {
		if f.ComputedExpr != nil {
			continue
		}
		name := f.Alias
		if name == "" {
			name = f.Name
		}
		if name == "" {
			name = f.Source
		}
		members = append(members, name+":string")
	}
	if len(members) == 0 {
		return "array<string>"
	}
	return "array<struct<" + strings.Join(members, ",") + ">>"
}

func dateFormat(dataType string) string {
	dataType = strings.TrimSpace(dataType)
	if !strings.HasPrefix(dataType, "date(") || !strings.HasSuffix(dataType, ")") {
		return ""
	}
	format := strings.TrimSuffix(strings.TrimPrefix(dataType, "date("), ")")
	format = strings.ReplaceAll(format, "YYYY", "yyyy")
	format = strings.ReplaceAll(format, "DD", "dd")
	return format
}

func buildDateCastExpression(expr, dataType string) string {
	format := dateFormat(dataType)
	if format == "" {
		return expr + fmt.Sprintf(".cast(%q)", dataType)
	}
	return fmt.Sprintf("F.to_date(%s, %q)", expr, format)
}

func splitFields(fields []*ast.FieldDef) (regular, computed []*ast.FieldDef) {
	for _, f := range fields {
		if f.ComputedExpr != nil {
			computed = append(computed, f)
		} else {
			regular = append(regular, f)
		}
	}
	return
}

func buildAliasMap(fields []*ast.FieldDef) map[string]string {
	m := make(map[string]string)
	for _, f := range fields {
		alias := f.Alias
		if alias == "" {
			alias = f.Name
		}
		if alias == "" {
			alias = f.Source
		}
		if f.Source != "" {
			m[f.Source] = alias
			if dot := strings.LastIndex(f.Source, "."); dot >= 0 {
				m[f.Source[dot+1:]] = alias
			}
		}
		if f.Name != "" {
			m[f.Name] = alias
		}
	}
	return m
}

func emitComputedColumn(w io.Writer, varName string, f *ast.FieldDef, nameMap map[string]string) error {
	if f.ComputedExpr == nil {
		return nil
	}
	left := f.ComputedExpr.Left
	right := f.ComputedExpr.Right
	if a, ok := nameMap[left]; ok {
		left = a
	}
	if a, ok := nameMap[right]; ok {
		right = a
	}
	expr := fmt.Sprintf("(F.col(%q) %s F.col(%q))", left, f.ComputedExpr.Operator, right)
	if f.DataType != "" {
		expr += fmt.Sprintf(".cast(%q)", f.DataType)
	}
	_, err := fmt.Fprintf(w, "%s = %s.withColumn(%q, %s)\n", varName, varName, f.Alias, expr)
	return err
}

func splitExplodePath(path string) (col, jsonPath string) {
	i := strings.Index(path, ".")
	if i < 0 {
		return path, "$"
	}
	return path[:i], "$." + path[i+1:]
}

func lastPathPart(path string) string {
	i := strings.LastIndex(path, ".")
	if i < 0 {
		return path
	}
	return path[i+1:]
}

func buildDerivedFieldExpr(f *ast.FieldDef) string {
	alias := f.Alias
	if alias == "" {
		alias = f.Name
	}
	expr := fmt.Sprintf("F.col(%q).alias(%q)", f.Name, alias)
	for _, step := range f.PreTransforms {
		if step.Type == "cast" && len(step.Args) > 0 {
			castType := strings.Join(step.Args, "")
			expr = buildDateCastExpression(strings.TrimSuffix(expr, fmt.Sprintf(".alias(%q)", alias)), castType)
			expr += fmt.Sprintf(".alias(%q)", alias)
		}
	}
	if f.DataType != "" && len(f.PreTransforms) == 0 {
		if strings.HasPrefix(f.DataType, "date(") {
			expr = buildDateCastExpression(strings.TrimSuffix(expr, fmt.Sprintf(".alias(%q)", alias)), f.DataType)
			expr += fmt.Sprintf(".alias(%q)", alias)
		} else {
			expr += fmt.Sprintf(".cast(%q)", f.DataType)
		}
	}
	return expr
}

func buildJsonFieldExpr(f *ast.FieldDef, jsonCol string) string {
	col := f.JsonColumn
	if col == "" {
		col = jsonCol
	}
	source := f.Source
	if source == "" {
		source = f.Name
	}
	alias := f.Alias
	if alias == "" {
		alias = f.Name
	}
	expr := fmt.Sprintf("F.get_json_object(F.col(%q), %q)", col, "$."+source)
	for _, step := range f.PreTransforms {
		if step.Type == "cast" && len(step.Args) > 0 {
			castType := strings.Join(step.Args, "")
			expr = buildDateCastExpression(expr, castType)
		}
	}
	if f.DataType != "" && len(f.PreTransforms) == 0 {
		if strings.HasPrefix(f.DataType, "date(") {
			expr = buildDateCastExpression(expr, f.DataType)
		} else {
			expr += fmt.Sprintf(".cast(%q)", f.DataType)
		}
	}
	expr += fmt.Sprintf(".alias(%q)", alias)
	return expr
}
