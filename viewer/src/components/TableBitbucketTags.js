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
  { key: 'displayId', name: 'displayId', width: 300, resizable: true, sortable: true },
  { key: 'date', name: 'date', width: 250, resizable: true, sortable: true },
  { key: 'latestCommit', name: 'latestCommit', width: 400, resizable: true, sortable: true },
];

//	the tags of a bitbucket repository, each with the commit it names and its date, oldest first
//
// @implements SR_3@1.2.1
export default function TableBitbucketTags ({ initialRows }) {

	function rowKeyGetter(row) {
		return row.displayId;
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
