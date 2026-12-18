import 'react-data-grid/lib/styles.css';
import FilteredGrid from './FilteredGrid';

//	the entries of a folder of an svn system, as /svn/entries answers them

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}

const columns = [
  { key: 'path', name: 'path', width: 500, resizable: true, sortable: true },
  { key: 'type', name: 'type', width: 100, resizable: true, sortable: true },
  { key: 'size', name: 'size', width: 120, resizable: true, sortable: true },
  { key: 'revisionID', name: 'revision', width: 100, resizable: true, sortable: true },
  { key: 'createdAt', name: 'createdAt', width: 250, resizable: true, sortable: true },
  { key: 'createdFrom', name: 'createdFrom', width: 200, resizable: true, sortable: true },
];


//	the entries of an svn folder, each with its path
//
// @implements SR_4@1.2.1
export default function TableSvnEntries({ initialRows }) {
  return (
    <FilteredGrid
      columns={columns} rows={initialRows}
      renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
      rowKeyGetter={(row) => row.path}
      style={{ height: 800 }}
    />
  );
}
