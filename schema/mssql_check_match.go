package schema

func (g *Generator) checkKey(table QualifiedName, constraintName Ident) string {
	return normalizeNameKey(table, g.defaultSchema, g.mode, g.legacyIgnoreQuotes, g.config.MysqlLowerCaseTableNames) +
		":" + normalizeIdentKey(constraintName, g.mode, g.legacyIgnoreQuotes, g.config.MysqlLowerCaseTableNames)
}

// Reserve named constraints for their own desired definitions before pairing by expression.
func (g *Generator) findAvailableMssqlCheck(current, desired *Table, check *CheckDefinition) *CheckDefinition {
	available := func(candidate *CheckDefinition) bool {
		return candidate != nil && !g.handledChecks[g.checkKey(current.name, candidate.constraintName)] &&
			(candidate.constraintName.IsEmpty() || g.findCheckConstraintInTable(desired, candidate.constraintName) == nil) &&
			g.areSameCheckDefinition(candidate, check)
	}
	for i := range current.checks {
		if available(&current.checks[i]) {
			return &current.checks[i]
		}
	}
	for _, col := range getSortedColumns(current.columns) {
		if available(col.check) {
			return col.check
		}
	}
	return nil
}

func (g *Generator) isCandidateUnmatchedCheck(currentTable, desiredTable *Table, candidate *CheckDefinition) bool {
	if g.handledChecks[g.checkKey(currentTable.name, candidate.constraintName)] {
		return false
	}
	return g.findCheckConstraintInTable(desiredTable, candidate.constraintName) == nil &&
		g.findCheckConstraintByDefinition(desiredTable, candidate) == nil
}

func (g *Generator) findCheckConstraintByExprInList(currentTable, desiredTable *Table, check *CheckDefinition) *CheckDefinition {
	if check == nil {
		return nil
	}
	for i := range currentTable.checks {
		candidate := &currentTable.checks[i]
		if !g.isCandidateUnmatchedCheck(currentTable, desiredTable, candidate) {
			continue
		}
		if g.areSameCheckExprs(g.typed(candidate.definition, check.definition)) {
			return candidate
		}
	}
	return nil
}

func (g *Generator) findUnmatchedSingleColumnCheck(currentTable, desiredTable *Table, colName Ident) *CheckDefinition {
	for i := range currentTable.checks {
		candidate := &currentTable.checks[i]
		if !g.isCandidateUnmatchedCheck(currentTable, desiredTable, candidate) {
			continue
		}
		cols := collectCheckColumnNames(candidate.definition)
		if len(cols) == 0 {
			continue
		}
		singleCol := true
		for _, col := range cols {
			if !g.identsEqual(col, colName) {
				singleCol = false
				break
			}
		}
		if singleCol {
			return candidate
		}
	}
	return nil
}
