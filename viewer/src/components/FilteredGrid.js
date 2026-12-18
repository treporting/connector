import { createContext, useCallback, useContext, useMemo, useState } from 'react';
import ReactDataGrid from 'react-data-grid';

//	a table with a filter box in the head of each column
//
//	Every table of this viewer listed what a system answered, and none could
//	be narrowed: the columns said filterable: true, a leftover of version 5 of
//	react-data-grid, which dropped its own filter row in version 7. viewer-trace
//	draws the box into the header cell and hands the grid the rows already
//	filtered; this does the same, once for all tables rather than a copy in
//	each. A table hands its columns and rows in as it handed them to the grid,
//	and everything else goes on to the grid unchanged.

//	the room a table has, which Frame measures: the window less its navbar
//	and its status band
//
//	Every table carried height: 800, so a window taller than that left the end
//	of the table and the status band apart. viewer-trace hands each of its
//	tables the room the page measured; here Frame measures it once and every
//	table reads it, so none of them has to be told. Outside a Frame there is
//	none, and a table keeps the height it was given.
export const TableRoom = createContext(null);

//	the header cell: the name and the box under it
//
//	The clicks and keys are held back: the header cell is the sort button, and
//	the grid reads the arrow keys as navigation.
function FilterHeader({ column, value, onChange }) {
	return (
		<div style={{ display: 'flex', flexDirection: 'column', lineHeight: '1.6em' }}>
			<span>{column.name}</span>
			<input
				style={{ width: '90%', fontSize: '0.85em' }}
				value={value || ''}
				placeholder="filter"
				aria-label={'filter ' + column.name}
				onChange={(e) => onChange(column.key, e.target.value)}
				onClick={(e) => e.stopPropagation()}
				onKeyDown={(e) => e.stopPropagation()}
			/>
		</div>
	);
}

//	a value as the filter reads it: an object - a commit, an author - as its
//	json, which is what the cells that show one write
export function textOf(value) {
	if (value === null || value === undefined) {
		return '';
	}
	if (typeof value === 'object') {
		return JSON.stringify(value);
	}
	return String(value);
}

//	a row survives when every filter is a part of its column, ignoring case
export function matchesFilters(row, filters) {
	return Object.keys(filters).every((key) => {
		const wanted = (filters[key] || '').trim().toLowerCase();
		if (wanted === '') {
			return true;
		}
		return textOf(row[key]).toLowerCase().includes(wanted);
	});
}

export default function FilteredGrid({ columns, rows, ...grid }) {

	const [filters, setFilters] = useState({});
	const setFilter = useCallback((key, value) => {
		setFilters((previous) => ({ ...previous, [key]: value }));
	}, []);

	const filtering = useMemo(() => columns.map((column) => ({
		...column,
		renderHeaderCell: (props) => (
			<FilterHeader column={props.column} value={filters[column.key]} onChange={setFilter} />
		),
	})), [columns, filters, setFilter]);

	const room = useContext(TableRoom);
	const style = room ? { ...grid.style, height: room } : grid.style;

	const shown = useMemo(
		() => (Array.isArray(rows) ? rows : []).filter((row) => matchesFilters(row, filters)),
		[rows, filters]);

	return (
		<ReactDataGrid
			headerRowHeight={62}
			{...grid}
			style={style}
			columns={filtering}
			rows={shown} />
	);
}
