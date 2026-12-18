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
  { key: 'description', name: 'description', width: 500, resizable: true, sortable: true },
  { key: 'archived', name: 'archived', width: 100, resizable: true, sortable: true, renderCell: CellFormatterBoolean },
  { key: 'assignee', name: 'assignee', width: 200, resizable: true, sortable: true },
  { key: 'id', name: 'id', width: 120, resizable: true, sortable: true },
];

//	the components of a jira project
export default function TableJiraComponents ({ initialRows }) {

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
