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
  { key: 'id', name: 'id', width: 150, resizable: true, sortable: true, filterable: true },
  { key: 'name', name: 'name', width: 300, resizable: true, sortable: true, filterable: true },
  { key: 'description', name: 'description', width: 500, resizable: true, sortable: true, filterable: true },
  { key: 'visibility', name: 'visibility', width: 100, resizable: true, sortable: true, filterable: true },
  { key: 'owner', name: 'owner', width: 500, resizable: true, sortable: true, filterable: true, renderCell(props) {return (<CellFormatterJsonStringify value={props.row.owner} />);} },
];


//	the repositories of a github organization
//
// @implements SR_2@1.2.1
export default function TableGithubRepositories ({ initialRows }) {
	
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
