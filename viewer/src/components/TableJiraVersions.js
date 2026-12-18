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
  { key: 'name', name: 'name', width: 300, resizable: true, sortable: true },
  { key: 'releaseDate', name: 'releaseDate', width: 150, resizable: true, sortable: true },
  { key: 'released', name: 'released', width: 100, resizable: true, sortable: true, renderCell: CellFormatterBoolean },
  { key: 'archived', name: 'archived', width: 100, resizable: true, sortable: true, renderCell: CellFormatterBoolean },
  { key: 'id', name: 'id', width: 120, resizable: true, sortable: true },
];

//	the versions of a jira project, oldest first
//
// @implements SR_3@1.2.1
export default function TableJiraVersions ({ initialRows }) {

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
