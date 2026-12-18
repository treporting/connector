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
  { key: 'commit', name: 'commit', width: 500, resizable: true, sortable: true, filterable: true, renderCell(props) {return (<CellFormatterJsonStringify value={props.row.commit} />);} },
  { key: 'parents', name: 'parents', width: 300, resizable: true, sortable: true, filterable: true, renderCell(props) {return (<CellFormatterJsonStringify value={props.row.parents} />);} }
];


//	the commits of a github branch, each with its author and its date
//
// @implements SR_6@2.1.1
export default function TableGithubCommits ({ initialRows }) {
	
	function rowKeyGetter(row) {
		return row.sha;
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
