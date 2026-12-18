import 'react-data-grid/lib/styles.css';
import FilteredGrid from './FilteredGrid';

// additional info at .. 
// https://adazzle.github.io/react-data-grid/

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}

const columns = [
  { key: 'id', name: 'id', width: 150, resizable: true, sortable: true, filterable: true },
  { key: 'login', name: 'login', width: 400, resizable: true, sortable: true, filterable: true }
];


//	the organizations of a github system
//
// @implements SR_1@1.2.1
export default function TableGithubOrganizations ({ initialRows }) {
	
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
