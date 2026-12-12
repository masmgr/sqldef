package schema

func (g *Generator) isColumnRenamed(desiredTable *Table, colName Ident) bool {
	for _, desiredColumn := range getSortedColumns(desiredTable.columns) {
		if !desiredColumn.renamedFrom.IsEmpty() && g.identsEqual(desiredColumn.renamedFrom, colName) {
			return true
		}
	}
	return false
}

func (g *Generator) shouldHoldBackCheckDrop(currentTable, desiredTable *Table, check CheckDefinition) bool {
	for _, colName := range collectCheckColumnNames(check.definition) {
		currentCol := g.findColumnByName(currentTable.columns, colName)
		if currentCol == nil || g.findColumnByName(desiredTable.columns, currentCol.name) != nil || g.isColumnRenamed(desiredTable, currentCol.name) {
			continue
		}
		if heldBack(g.config, g.alterTable(desiredTable.name, dropColumnAction{column: currentCol.name})) {
			return true
		}
	}
	return false
}
