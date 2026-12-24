package codegen

import (
	"strings"
	"testing"

	"github.com/derekmartinsdev/sieve/ast"
)

func generateTest(prog *ast.Program) string {
	var b strings.Builder
	if err := Generate(&b, prog); err != nil {
		panic(err)
	}
	return b.String()
}

func TestGenerateImports(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "main",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "b",
					Prefix: "p",
					Format: "delta",
				},
			},
		},
	}

	out := generateTest(prog)

	if !strings.Contains(out, "from pyspark.sql import SparkSession") {
		t.Error("output missing SparkSession import")
	}
	if !strings.Contains(out, "import pyspark.sql.functions as F") {
		t.Error("output missing pyspark functions import")
	}
}

func TestGenerateJsonSelectGetJsonObject(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "events",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "events",
					Format: "delta",
				},
				Extracts: []*ast.Extract{
					{
						JsonSelect: &ast.JsonSelect{
							Path: "message",
							Fields: []*ast.FieldDef{
								{Name: "id", Source: "id", JsonColumn: "message"},
								{Name: "name", Source: "name", JsonColumn: "message"},
							},
						},
					},
				},
			},
		},
	}

	out := generateTest(prog)

	if !strings.Contains(out, "F.get_json_object") {
		t.Error("output missing get_json_object call")
	}
}

func TestGenerateComputedColumns(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "sales",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "sales",
					Format: "delta",
				},
				Extracts: []*ast.Extract{
					{
						JsonSelect: &ast.JsonSelect{
							Path: "message",
							Fields: []*ast.FieldDef{
								{Name: "quantity", Source: "quantity", JsonColumn: "message"},
								{Name: "price", Source: "price", JsonColumn: "message"},
								{
									Name:         "total",
									Source:       "",
									Alias:        "total",
									ComputedExpr: &ast.BinaryExpr{Left: "quantity", Operator: "*", Right: "price"},
									JsonColumn:   "message",
								},
							},
						},
					},
				},
			},
		},
	}

	out := generateTest(prog)

	if !strings.Contains(out, "F.col") {
		t.Error("output missing F.col call")
	}
	if !strings.Contains(out, "(F.col(\"quantity\") * F.col(\"price\"))") {
		t.Error("output missing computed column pattern (F.col(q) * F.col(p))")
	}
	if !strings.Contains(out, "withColumn") {
		t.Error("output missing withColumn for computed column")
	}
}

func TestGenerateExplodeFromJson(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "events",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "events",
					Format: "delta",
				},
				Extracts: []*ast.Extract{
					{
						Explode: &ast.ExtractExplode{
							Path: "message.items",
							As:   "array",
							Fields: []*ast.FieldDef{
								{Name: "item_id", Source: "item_id", JsonColumn: "exploded"},
							},
						},
					},
				},
			},
		},
	}

	out := generateTest(prog)

	if !strings.Contains(out, "F.from_json") {
		t.Error("output missing from_json call")
	}
	if !strings.Contains(out, "F.explode") {
		t.Error("output missing explode call")
	}
	if !strings.Contains(out, "array<struct<item_id:string>>") {
		t.Errorf("output missing explode field schema array<struct<...>>, got:\n%s", out)
	}
	if strings.Contains(out, "array<string>") {
		t.Errorf("explode schema must use fields, not array<string>:\n%s", out)
	}
}

func TestGenerateDateDslUsesPySparkDateFormat(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "dates",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "dates",
					Format: "delta",
				},
				Extracts: []*ast.Extract{
					{
						JsonSelect: &ast.JsonSelect{
							Path: "message",
							Fields: []*ast.FieldDef{
								{
									Name:       "positionDate",
									Alias:      "position_date",
									Source:     "positionDate",
									DataType:   "date(YYYY-MM-DD)",
									JsonColumn: "message",
								},
							},
						},
					},
				},
			},
		},
	}

	out := generateTest(prog)

	if !strings.Contains(out, `F.to_date(`) {
		t.Errorf("date DSL did not generate F.to_date, got:\n%s", out)
	}
	if !strings.Contains(out, `"yyyy-MM-dd"`) {
		t.Errorf("date DSL did not convert YYYY-MM-DD to PySpark format, got:\n%s", out)
	}
}

func TestGenerateJoinUsesLeftDataFrame(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "trade_join",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "trades",
					Format: "delta",
				},
			},
			&ast.Section{
				Name: "position_join",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "positions",
					Format: "parquet",
				},
			},
			&ast.Section{
				Name: "joined",
				Joins: []*ast.Join{
					{
						Left:  "trade_join",
						Right: "position_join",
						Condition: &ast.JoinCondition{
							LeftRefs:  []string{"trade_join.trade_id"},
							RightRefs: []string{"position_join.trade_id"},
						},
						JoinType: "inner",
					},
				},
			},
		},
	}

	out := generateTest(prog)

	if !strings.Contains(out, `df_joined = df_trade_join.alias("trade_join").join(df_position_join.alias("position_join")`) {
		t.Errorf("join did not use df_<join.Left> on the left, got:\n%s", out)
	}
}

func TestGenerateTransformChainsWithColumn(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "clean",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "raw",
					Format: "delta",
				},
				Transforms: []ast.TransformChain{
					{
						Alias: "user_id",
						Steps: []ast.TransformStep{
							{Type: "col", Args: []string{"raw_id"}},
							{Type: "hash"},
						},
					},
				},
			},
		},
	}

	out := generateTest(prog)

	if strings.Count(out, ".withColumn(") < 2 {
		t.Errorf("expected at least 2 withColumn calls, got %d\n%s", strings.Count(out, ".withColumn("), out)
	}
}

func TestGenerateSinkWriteFormatMode(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "output",
				Source: &ast.Source{
					From:   "s3",
					Bucket: "data",
					Prefix: "raw",
					Format: "delta",
				},
				Sink: &ast.Sink{
					To:     "s3",
					Bucket: "output",
					Prefix: "processed",
					Format: "delta",
					Mode:   "overwrite",
				},
			},
		},
	}

	out := generateTest(prog)

	if !strings.Contains(out, ".write.format(\"delta\").mode(\"overwrite\").save(\"s3a://output/processed\")") {
		t.Errorf("output missing write.format.mode.save pattern\ngot:\n%s", out)
	}
}

func TestValidateMissingExtractedField(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "_derived",
				Extracts: []*ast.Extract{{
					JsonSelect: &ast.JsonSelect{Fields: []*ast.FieldDef{{
						Name:     "total",
						Alias:    "total",
						DataType: "decimal(18,2)",
						ComputedExpr: &ast.BinaryExpr{
							Left:     "quantity",
							Operator: "*",
							Right:    "price",
							Line:     1,
							Column:   1,
						},
						Line:   1,
						Column: 1,
					}}},
				}},
			},
		},
	}

	diagnostics := ValidateProgram(prog)
	found := false
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "E105" && strings.Contains(diagnostic.String(), "quantity") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected E105 diagnostics, got %+v", diagnostics)
	}
}

func TestValidateIncompatibleStringOperands(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "sales",
				Extracts: []*ast.Extract{{
					JsonSelect: &ast.JsonSelect{Fields: []*ast.FieldDef{
						{Name: "quantity", Alias: "quantity", DataType: "string"},
						{Name: "price", Alias: "price", DataType: "string"},
						{
							Name:     "total",
							Alias:    "total",
							DataType: "decimal(18,2)",
							ComputedExpr: &ast.BinaryExpr{
								Left:     "quantity",
								Operator: "*",
								Right:    "price",
							},
						},
					}},
				}},
			},
		},
	}

	diagnostics := ValidateProgram(prog)
	found := false
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W201" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected W201 warning, got %+v", diagnostics)
	}
}

func TestGenerateRejectsInvalidDerivedField(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "sales",
				Extracts: []*ast.Extract{{
					JsonSelect: &ast.JsonSelect{Fields: []*ast.FieldDef{{
						Name:     "total",
						Alias:    "total",
						DataType: "decimal(18,2)",
						ComputedExpr: &ast.BinaryExpr{
							Left:     "missing",
							Operator: "*",
							Right:    "also_missing",
						},
					}}},
				}},
			},
		},
	}

	var output strings.Builder
	err := Generate(&output, prog)
	if err == nil {
		t.Fatal("expected invalid derived field to be rejected")
	}
	if output.Len() != 0 {
		t.Fatalf("invalid program emitted output: %q", output.String())
	}
}

func TestValidateDuplicateDerivedAlias(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "sales",
				Extracts: []*ast.Extract{{
					JsonSelect: &ast.JsonSelect{Fields: []*ast.FieldDef{
						{Name: "quantity", Alias: "quantity", DataType: "decimal(18,2)"},
						{Name: "total", Alias: "total", DataType: "decimal(18,2)"},
						{
							Name:     "total",
							Alias:    "total",
							DataType: "decimal(18,2)",
							ComputedExpr: &ast.BinaryExpr{
								Left:     "quantity",
								Operator: "*",
								Right:    "quantity",
							},
						},
					}},
				}},
			},
		},
	}

	diagnostics := ValidateProgram(prog)
	if !hasDiagnosticCode(diagnostics, "E106") {
		t.Fatalf("expected E106 diagnostic, got %+v", diagnostics)
	}
}

func TestValidateDerivedFieldUsesFieldDefinedLater(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "sales",
				Extracts: []*ast.Extract{{
					JsonSelect: &ast.JsonSelect{Fields: []*ast.FieldDef{
						{
							Name:     "subtotal",
							Alias:    "subtotal",
							DataType: "decimal(18,2)",
							ComputedExpr: &ast.BinaryExpr{
								Left:     "quantity",
								Operator: "*",
								Right:    "price",
							},
						},
						{Name: "quantity", Alias: "quantity", DataType: "decimal(18,2)"},
						{Name: "price", Alias: "price", DataType: "decimal(18,2)"},
					}},
				}},
			},
		},
	}

	diagnostics := ValidateProgram(prog)
	if !hasDiagnosticCode(diagnostics, "E107") {
		t.Fatalf("expected E107 diagnostic, got %+v", diagnostics)
	}
}

func TestValidateInvalidDerivedResultType(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "sales",
				Extracts: []*ast.Extract{{
					JsonSelect: &ast.JsonSelect{Fields: []*ast.FieldDef{
						{Name: "quantity", Alias: "quantity", DataType: "decimal(18,2)"},
						{Name: "price", Alias: "price", DataType: "decimal(18,2)"},
						{
							Name:     "total",
							Alias:    "total",
							DataType: "not-a-type",
							ComputedExpr: &ast.BinaryExpr{
								Left:     "quantity",
								Operator: "*",
								Right:    "price",
							},
						},
					}},
				}},
			},
		},
	}

	diagnostics := ValidateProgram(prog)
	if !hasDiagnosticCode(diagnostics, "E108") {
		t.Fatalf("expected E108 diagnostic, got %+v", diagnostics)
	}
}

func TestValidateRedundantPreCast(t *testing.T) {
	prog := &ast.Program{
		Statements: []ast.Statement{
			&ast.Section{
				Name: "sales",
				Extracts: []*ast.Extract{{
					JsonSelect: &ast.JsonSelect{Fields: []*ast.FieldDef{{
						Name:     "quantity",
						Alias:    "quantity",
						DataType: "decimal(18,2)",
						PreTransforms: []ast.TransformStep{
							{Type: "cast", Args: []string{"decimal(18,2)"}},
						},
					}}},
				}},
			},
		},
	}

	diagnostics := ValidateProgram(prog)
	if !hasDiagnosticCode(diagnostics, "W202") {
		t.Fatalf("expected W202 diagnostic, got %+v", diagnostics)
	}
}

func hasDiagnosticCode(diagnostics []Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}
