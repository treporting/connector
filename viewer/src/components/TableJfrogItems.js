import 'react-data-grid/lib/styles.css';
import FilteredGrid from './FilteredGrid';

//	the folders and files directly below a folder of a jfrog repository, each
//	with its path from the repository on, whether it is a folder, the date of
//	its last change and who made it

function EmptyRowsRenderer() {
	return (
		<div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
			no data to show
		</div>
	);
}

const CellFormatterBoolean = ({ row, column }) => {
	return <div>{String(row[column.key])}</div>;
};

const columns = [
	{ key: 'path', name: 'path', width: 600, resizable: true, sortable: true },
	{ key: 'folder', name: 'folder', width: 100, resizable: true, sortable: true, renderCell: CellFormatterBoolean },
	{ key: 'lastModified', name: 'lastModified', width: 300, resizable: true, sortable: true },
	{ key: 'modifiedBy', name: 'modifiedBy', width: 150, resizable: true, sortable: true },
];

// @implements SR_4@1.2.1
export default function TableJfrogItems({ initialRows }) {
	function rowKeyGetter(row) {
		return row.path;
	}

	return (
		<FilteredGrid
			columns={columns} rows={initialRows}
			renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
			rowKeyGetter={rowKeyGetter}
			style={{ height: 800 }}
		/>
	);
}
