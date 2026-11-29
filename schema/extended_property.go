package schema

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sqldef/sqldef/v3/parser"
)

var extendedPropertyParamOrder = []string{
	"@name",
	"@value",
	"@level0type",
	"@level0name",
	"@level1type",
	"@level1name",
	"@level2type",
	"@level2name",
}

type extendedPropertyParamValue struct {
	value  string
	isNull bool
}

func (e *ExtendedProperty) sameValue(other *ExtendedProperty) bool {
	return e.isNull == other.isNull && (e.isNull || e.value == other.value)
}

func parseMssqlExec(stmt *parser.Exec, ddl string) (DDL, error) {
	if !strings.EqualFold(stmt.Name.Name.Name, "sp_addextendedproperty") {
		return nil, fmt.Errorf("unsupported type of SQL (only DDL is supported): %s", ddl)
	}
	schema := stmt.Name.Schema.Name
	if schema != "" && !strings.EqualFold(schema, "sys") && !strings.EqualFold(schema, "dbo") {
		return nil, fmt.Errorf("unsupported type of SQL (only DDL is supported): %s", ddl)
	}

	params, err := parseExtendedPropertyParams(stmt.Exprs)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, ddl)
	}

	name, ok := requireExtendedPropertyString(params, "@name")
	if !ok {
		return nil, fmt.Errorf("@name is required in sp_addextendedproperty: %s", ddl)
	}
	level0type, ok := requireExtendedPropertyString(params, "@level0type")
	if !ok || !strings.EqualFold(level0type, "SCHEMA") {
		return nil, fmt.Errorf("only TABLE and COLUMN extended properties are supported: %s", ddl)
	}
	level0name, ok := requireExtendedPropertyString(params, "@level0name")
	if !ok {
		return nil, fmt.Errorf("@level0name is required in sp_addextendedproperty: %s", ddl)
	}
	level1type, ok := requireExtendedPropertyString(params, "@level1type")
	if !ok || !strings.EqualFold(level1type, "TABLE") {
		return nil, fmt.Errorf("only TABLE and COLUMN extended properties are supported: %s", ddl)
	}
	level1name, ok := requireExtendedPropertyString(params, "@level1name")
	if !ok {
		return nil, fmt.Errorf("@level1name is required in sp_addextendedproperty: %s", ddl)
	}

	valParam, hasValue := params["@value"]
	isNull := !hasValue || valParam.isNull

	l2TypeParam, hasL2Type := params["@level2type"]
	l2NameParam, hasL2Name := params["@level2name"]
	l2TypeEmpty := !hasL2Type || l2TypeParam.isNull
	l2NameEmpty := !hasL2Name || l2NameParam.isNull

	var columnName Ident
	if !l2TypeEmpty || !l2NameEmpty {
		if l2TypeEmpty || l2NameEmpty || !strings.EqualFold(l2TypeParam.value, "COLUMN") || l2NameParam.value == "" {
			return nil, fmt.Errorf("only TABLE and COLUMN extended properties are supported: %s", ddl)
		}
		columnName = parser.NewIdent(l2NameParam.value, false)
	}

	return &ExtendedProperty{
		statement: ddl,
		name:      name,
		value:     valParam.value,
		isNull:    isNull,
		tableName: QualifiedName{
			Schema: parser.NewIdent(level0name, false),
			Name:   parser.NewIdent(level1name, false),
		},
		columnName: columnName,
	}, nil
}

func parseExtendedPropertyParams(exprs parser.Exprs) (map[string]extendedPropertyParamValue, error) {
	params := make(map[string]extendedPropertyParamValue, len(extendedPropertyParamOrder))
	seenNamed := false
	for i, expr := range exprs {
		if comp, ok := expr.(*parser.ComparisonExpr); ok && comp.Operator == parser.EqualStr {
			col, ok := comp.Left.(*parser.ColName)
			if !ok || !col.Qualifier.Name.IsEmpty() || !col.Qualifier.Schema.IsEmpty() || !strings.HasPrefix(col.Name.Name, "@") {
				return nil, fmt.Errorf("invalid parameter in sp_addextendedproperty")
			}
			paramName := strings.ToLower(col.Name.Name)
			if !slices.Contains(extendedPropertyParamOrder, paramName) {
				return nil, fmt.Errorf("unknown parameter %s in sp_addextendedproperty", col.Name.Name)
			}
			if _, exists := params[paramName]; exists {
				return nil, fmt.Errorf("duplicate parameter %s in sp_addextendedproperty", col.Name.Name)
			}
			val, err := extractExtendedPropertyValue(comp.Right)
			if err != nil {
				return nil, err
			}
			params[paramName] = val
			seenNamed = true
			continue
		}

		if seenNamed {
			return nil, fmt.Errorf("positional parameter cannot follow named parameter in sp_addextendedproperty")
		}
		if i >= len(extendedPropertyParamOrder) {
			return nil, fmt.Errorf("too many parameters in sp_addextendedproperty")
		}
		val, err := extractExtendedPropertyValue(expr)
		if err != nil {
			return nil, err
		}
		params[extendedPropertyParamOrder[i]] = val
	}
	return params, nil
}

func extractExtendedPropertyValue(expr parser.Expr) (extendedPropertyParamValue, error) {
	switch v := expr.(type) {
	case *parser.SQLVal:
		if v.Type == parser.StrVal || v.Type == parser.UnicodeStrVal {
			return extendedPropertyParamValue{value: string(v.Val)}, nil
		}
	case *parser.NullVal:
		return extendedPropertyParamValue{isNull: true}, nil
	}
	return extendedPropertyParamValue{}, fmt.Errorf("extended property parameter value must be a string literal or NULL")
}

func requireExtendedPropertyString(params map[string]extendedPropertyParamValue, key string) (string, bool) {
	p, ok := params[key]
	if !ok || p.isNull || p.value == "" {
		return "", false
	}
	return p.value, true
}

// FormatMssqlAddExtendedProperty formats an EXEC sys.sp_addextendedproperty statement
// for a SQL Server table (columnName == "") or column. A nil value renders as NULL.
func FormatMssqlAddExtendedProperty(schemaName, tableName, columnName, name string, value *string) string {
	val, isNull := "", true
	if value != nil {
		val, isNull = *value, false
	}
	return formatMssqlExtendedProperty("sys.sp_addextendedproperty", true, name, val, isNull, schemaName, tableName, columnName)
}

func formatMssqlExtendedProperty(proc string, includeValue bool, name, value string, isNull bool, schemaName, tableName, columnName string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "EXEC %s @name = %s", proc, quoteMssqlUnicodeString(name))
	if includeValue {
		valExpr := "NULL"
		if !isNull {
			valExpr = quoteMssqlUnicodeString(value)
		}
		fmt.Fprintf(&b, ", @value = %s", valExpr)
	}
	fmt.Fprintf(&b, ", @level0type = N'SCHEMA', @level0name = %s, @level1type = N'TABLE', @level1name = %s",
		quoteMssqlUnicodeString(schemaName),
		quoteMssqlUnicodeString(tableName),
	)
	if columnName != "" {
		fmt.Fprintf(&b, ", @level2type = N'COLUMN', @level2name = %s", quoteMssqlUnicodeString(columnName))
	}
	return b.String()
}

func quoteMssqlUnicodeString(s string) string {
	return "N'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func (g *Generator) generateDDLsForExtendedProperty(desired *ExtendedProperty) []statement {
	current := g.findExtendedProperty(g.currentExtendedProperties, desired)
	if current == nil {
		prop := *desired
		g.currentExtendedProperties = append(g.currentExtendedProperties, &prop)
		return []statement{extendedPropertyStatement{action: extendedPropertyAdd, prop: *desired}}
	}
	if !current.sameValue(desired) {
		current.value = desired.value
		current.isNull = desired.isNull
		return []statement{extendedPropertyStatement{action: extendedPropertyUpdate, prop: *desired}}
	}
	return nil
}

func (g *Generator) findExtendedProperty(props []*ExtendedProperty, target *ExtendedProperty) *ExtendedProperty {
	for _, prop := range props {
		if !g.qualifiedNamesEqual(prop.tableName, target.tableName) {
			continue
		}
		if prop.columnName.IsEmpty() != target.columnName.IsEmpty() {
			continue
		}
		if !prop.columnName.IsEmpty() && !g.identsEqual(prop.columnName, target.columnName) {
			continue
		}
		if strings.EqualFold(prop.name, target.name) {
			return prop
		}
	}
	return nil
}

func (g *Generator) isExtendedPropertyOnDroppedTable(prop *ExtendedProperty) bool {
	for _, dropped := range g.droppedTableNames {
		if g.qualifiedNamesEqual(prop.tableName, dropped) {
			return true
		}
	}
	return false
}

func (g *Generator) isExtendedPropertyOnDroppedColumn(prop *ExtendedProperty) bool {
	key := g.droppedColumnKey(prop.tableName.Schema, prop.tableName.Name, prop.columnName)
	return g.droppedColumns[key]
}

func (g *Generator) renameCurrentExtendedPropertiesTable(oldName, newName QualifiedName) {
	for _, prop := range g.currentExtendedProperties {
		if g.qualifiedNamesEqual(prop.tableName, oldName) {
			prop.tableName = newName
		}
	}
}

func (g *Generator) renameCurrentExtendedPropertiesColumn(tableName QualifiedName, oldColumn, newColumn Ident) {
	for _, prop := range g.currentExtendedProperties {
		if !prop.columnName.IsEmpty() &&
			g.qualifiedNamesEqual(prop.tableName, tableName) &&
			g.identsEqual(prop.columnName, oldColumn) {
			prop.columnName = newColumn
		}
	}
}
