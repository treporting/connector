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
  { key: 'key', name: 'key', width: 200, resizable: true, sortable: true },
  { key: 'name', name: 'name', width: 400, resizable: true, sortable: true },
  { key: 'type', name: 'type', width: 150, resizable: true, sortable: true },
];

//	the projects of a bitbucket data center, or the workspaces of bitbucket cloud
//
// @implements SR_1@1.2.1
export default function TableBitbucketProjects ({ initialRows }) {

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
