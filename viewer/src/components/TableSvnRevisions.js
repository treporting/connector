import 'react-data-grid/lib/styles.css';
import FilteredGrid from './FilteredGrid';

//	the revisions of a folder of an svn system, as /svn/revisions answers them

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}

//	the paths a revision changed, each with what happened to it
export function changedPaths(revision) {
  const of = (list, what) => (list || []).map((p) => what + ' ' + p.path);
  return [
    ...of(revision.added, 'A'),
    ...of(revision.modified, 'M'),
    ...of(revision.replaced, 'R'),
    ...of(revision.deleted, 'D'),
  ];
}

const columns = [
  { key: 'id', name: 'revision', width: 100, resizable: true, sortable: true },
  { key: 'createdAt', name: 'createdAt', width: 250, resizable: true, sortable: true },
  { key: 'createdFrom', name: 'createdFrom', width: 160, resizable: true, sortable: true },
  { key: 'comment', name: 'comment', width: 400, resizable: true, sortable: true },
  { key: 'changed', name: 'changed', width: 600, resizable: true },
];

// @implements SR_6@2.1.1
export default function TableSvnRevisions({ initialRows }) {
  const rows = (initialRows || []).map((r) => ({ ...r, changed: changedPaths(r).join(', ') }));
  return (
    <FilteredGrid
      columns={columns} rows={rows}
      renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
      rowKeyGetter={(row) => row.id}
      style={{ height: 800 }}
    />
  );
}
