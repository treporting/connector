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
  { key: 'name', name: 'name', width: 400, resizable: true, sortable: true, filterable: true },
  { key: 'commit', name: 'commit', width: 600, resizable: true, sortable: true, filterable: true, renderCell(props) {return (<CellFormatterJsonStringify value={props.row.commit} />);} }
];


//	the tags of a github repository
//
// @implements SR_3@1.2.1
export default function TableGithubTags ({ initialRows }) {
	
	function rowKeyGetter(row) {
		return row.name;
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
