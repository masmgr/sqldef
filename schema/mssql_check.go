package schema

import (
	"reflect"

	"github.com/sqldef/sqldef/v3/parser"
)

func collectCheckColumnNames(expr parser.Expr) []Ident {
	var cols []Ident
	var visit func(v reflect.Value)
	visit = func(v reflect.Value) {
		v = unwrapInterface(v)
		if !v.IsValid() || (v.Kind() == reflect.Pointer && v.IsNil()) {
			return
		}
		if col, ok := v.Interface().(*parser.ColName); ok {
			cols = append(cols, col.Name)
			return
		}
		visitChildren(v, visit)
	}
	visit(reflect.ValueOf(expr))
	return cols
}
