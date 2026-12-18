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
  { key: 'key', name: 'key', width: 300, resizable: true, sortable: true },
  { key: 'description', name: 'description', width: 600, resizable: true, sortable: true },
  { key: 'type', name: 'type', width: 100, resizable: true, sortable: true },
  { key: 'packageType', name: 'packageType', width: 150, resizable: true, sortable: true },
];


//	the repositories of a jfrog system
//
// @implements SR_2@1.2.1
export default function TableJfrogRepositories ({ initialRows }) {
	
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
