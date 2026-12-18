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

const CellFormatterJsonStringify = ({ value }) => {
	return <div>{JSON.stringify(value)}</div>;
};

const columns = [
  { key: 'sha', name: 'sha', width: 400, resizable: true, sortable: true, filterable: true },
  { key: 'path', name: 'path', width: 800, resizable: true, sortable: true, filterable: true, formatter: CellFormatterJsonStringify },
  { key: 'mode', name: 'mode', width: 100, resizable: true, sortable: true, filterable: true, formatter: CellFormatterJsonStringify },
  { key: 'type', name: 'type', width: 100, resizable: true, sortable: true, filterable: true, formatter: CellFormatterJsonStringify }
];


//	the files of a github branch, tag or commit, each with its path
//
// @implements SR_4@1.2.1
export default function TableGithubFiles ({ initialRows }) {
	
	function rowKeyGetter(row) {
		return row.sha + "_" +  row.path + "_" +  row.mode  + "_" +  row.type;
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
