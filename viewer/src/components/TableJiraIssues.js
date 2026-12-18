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
  { key: 'key', name: 'key', width: 150, resizable: true, sortable: true },
  { key: 'type', name: 'type', width: 150, resizable: true, sortable: true },
  { key: 'summary', name: 'summary', width: 600, resizable: true, sortable: true },
  { key: 'updated', name: 'updated', width: 250, resizable: true, sortable: true },
];

//	the issues of a jira project fixed in a version
export default function TableJiraIssues ({ initialRows }) {

	function rowKeyGetter(row) {
		return row.key;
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
