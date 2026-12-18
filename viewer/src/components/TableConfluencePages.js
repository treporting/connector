import 'react-data-grid/lib/styles.css';
import FilteredGrid from './FilteredGrid';

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}

const columns = [
  { key: 'path', name: 'path', width: 700, resizable: true, sortable: true },
  { key: 'id', name: 'id', width: 150, resizable: true, sortable: true },
  { key: 'version', name: 'version', width: 100, resizable: true, sortable: true },
  { key: 'when', name: 'when', width: 250, resizable: true, sortable: true },
  { key: 'author', name: 'author', width: 200, resizable: true, sortable: true },
];

//	the pages of a confluence space, each with its path of page titles from the top of the space
//
// @implements SR_4@1.2.1
export default function TableConfluencePages ({ initialRows }) {

	function rowKeyGetter(row) {
		return row.id;
	}

	return (
		<FilteredGrid
			columns={columns} rows={initialRows}
			renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
			rowKeyGetter={rowKeyGetter}
			style={{height: 800}}
		/>
	);
}
