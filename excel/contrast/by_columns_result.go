package contrast

type ByColumnsResult struct {
	catalog CatalogResult
	sheets  []ByColumnsSheetResult
}

type ByColumnsSheetResult struct {
	hasChanged bool
	sheetName  string
	columns    ByColumnsChanges
}

type ByColumnsChanges struct {
	modified []ColumnResult
	added    []ColumnData
	deleted  []ColumnData
}

func (r *ByColumnsChanges) addAddedColumn(colIndex int, data []string) {
	r.added = append(r.added, ColumnData{colIndex, data})
}

func (r *ByColumnsChanges) addDeletedColumn(colIndex int, data []string) {
	r.deleted = append(r.deleted, ColumnData{colIndex, data})
}

func (r *ByColumnsChanges) addModifiedColumn(colIndex int, cellsRet []ColumnCellResult) {
	r.modified = append(r.modified, ColumnResult{colIndex, cellsRet})
}

func (r *ByColumnsChanges) modifiedToCellResult() []CellResult {
	var cellsRet []CellResult

	for _, col := range r.modified {
		cells := col.toCell()
		cellsRet = append(cellsRet, cells...)
	}

	return cellsRet
}

type ColumnResult struct {
	col   int
	cells []ColumnCellResult
}

func (r *ColumnResult) toCell() []CellResult {
	var cells []CellResult
	for _, cell := range r.cells {
		cells = append(cells, CellResult{
			row:    cell.row,
			col:    r.col,
			action: cell.action,
			value:  cell.value,
		})
	}

	return cells
}

type ColumnCellResult struct {
	row    int
	action int
	value  string
}
