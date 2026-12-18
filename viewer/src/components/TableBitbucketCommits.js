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
  { key: 'displayId', name: 'displayId', width: 130, resizable: true, sortable: true },
  { key: 'author', name: 'author', width: 200, resizable: true, sortable: true },
  { key: 'date', name: 'date', width: 250, resizable: true, sortable: true },
  { key: 'message', name: 'message', width: 400, resizable: true, sortable: true },
  { key: 'files', name: 'files', width: 600, resizable: true, sortable: true },
];

//	the commits of a branch, each with its author, its date and the files it changed
//
// @implements SR_6@2.1.1
export default function TableBitbucketCommits ({ initialRows }) {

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
