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
  { key: 'slug', name: 'slug', width: 300, resizable: true, sortable: true },
  { key: 'name', name: 'name', width: 400, resizable: true, sortable: true },
  { key: 'scmId', name: 'scmId', width: 100, resizable: true, sortable: true },
  { key: 'public', name: 'public', width: 100, resizable: true, sortable: true, renderCell: CellFormatterBoolean },
];

//	the repositories of a bitbucket project or workspace
//
// @implements SR_2@1.2.1
export default function TableBitbucketRepositories ({ initialRows }) {

	function rowKeyGetter(row) {
		return row.slug;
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
