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
  { key: 'type', name: 'type', width: 120, resizable: true, sortable: true },
];

//	the files a commit changed, each with its path and how
//
// @implements SR_6@2.1.1
export default function TableBitbucketChanges ({ initialRows }) {

	function rowKeyGetter(row) {
		return row.path;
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
