import 'react-data-grid/lib/styles.css';
import FilteredGrid from './FilteredGrid';

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}

const CellFormatterBoolean = ({ row, column }) => {
	return <div>{String(row[column.key])}</div>;
};

const columns = [
  { key: 'displayId', name: 'displayId', width: 400, resizable: true, sortable: true },
  { key: 'latestCommit', name: 'latestCommit', width: 400, resizable: true, sortable: true },
  { key: 'isDefault', name: 'isDefault', width: 100, resizable: true, sortable: true, renderCell: CellFormatterBoolean },
];

//	the branches of a bitbucket repository, each with the commit it points to
//
// @implements SR_3@1.2.1
export default function TableBitbucketBranches ({ initialRows }) {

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
