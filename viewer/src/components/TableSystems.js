import 'react-data-grid/lib/styles.css';
import FilteredGrid from './FilteredGrid';
import { Menu, Item, Separator, useContextMenu } from 'react-contexify';
import 'react-contexify/ReactContexify.css';
import { apiBase } from '../urls';

const MENU_ID = 'context menu';

const columns = [
  { key: 'id', name: 'id', width: 80, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'system', name: 'system', width: 120, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'urlBase', name: 'urlBase', width: 300, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'urlRoot', name: 'urlRoot', width: 200, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'username', name: 'username', width: 120, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'email', name: 'email', width: 250, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'project', name: 'project', width: 120, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'name', name: 'name', width: 200, resizable: true, sortable: false, filterable: false, frozen: true, },
  { key: 'keys', name: 'keys', width: 200, resizable: true, sortable: false, filterable: false, frozen: true, },
];

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}


//	the source systems, each with its kind and its urls and without its password; removed from its context menu
//
// @implements SR_10@1.1.1, SR_11@1.1.1
export default function TableSystems ({ initialRows, onContextMenuChange, onContextMenuDelete }) {
	const { show } = useContextMenu({
		id: MENU_ID,
	});
	
	let callbackOnContextMenuChange = onContextMenuChange;
	let callbackOnContextMenuDelete = onContextMenuDelete;
			
	function handleContextMenu(args, event){
//console.log(". handleContextMenu")	
//console.log(event);
//console.log(args);
      show({
        event,
        props: {
            id: args.row.id,
            system: args.row.system
        }
      })
	}

	// single event handler for all items but you don't have too :)
	const handleItemClick = ({ id, props }) => {
//console.log(". handleItemClick .. id = " + props.id + ", system = " + props.system)

		switch (id) {
		  case "open":
			
				//
				//	This one builds a page url, not an api one, so it carries
				//	no /api/v1 - the prefix went onto every baseUrl in this
				//	viewer on 2026-08-26 and should not have come here.
				//
				var baseUrl = apiBase(window.location);

				var reqUrl = baseUrl;
				
				if (props.system == "GITHUB") {
					reqUrl = reqUrl + "/app-connector-github.html?systemId=" + props.id;
				} else if (props.system == "JFROG") {
					reqUrl = reqUrl + "/app-connector-jfrog.html?systemId=" + props.id;
				} else if (props.system == "SVN") {
					reqUrl = reqUrl + "/app-connector-svn.html?systemId=" + props.id;
				} else if (props.system == "BITBUCKET") {
					reqUrl = reqUrl + "/app-connector-bitbucket.html?systemId=" + props.id;
				} else if (props.system == "CONFLUENCE") {
					reqUrl = reqUrl + "/app-connector-confluence.html?systemId=" + props.id;
				} else if (props.system == "JIRA") {
					reqUrl = reqUrl + "/app-connector-jira.html?systemId=" + props.id;
				}
				console.log('reqUrl = ' + reqUrl);
				
				var win = window.open(reqUrl, '_blank');
				win.focus();
			
			break;
		  case "change":
  		    callbackOnContextMenuChange(props.id, props.system)
			break;
		  case "delete":
  		    callbackOnContextMenuDelete(props.id, props.system)
			break;
		}
	}
  
	function rowKeyGetter(row) {
		return row.id;
	}
/*
	function onCellClick(args, event) {
		console.log(".. onCellClick");
		console.log(event);
		console.log(args);
	};
	function onCellContextMenu(args, event) {
		console.log(".. onCellContextMenu");
		console.log(event);
		console.log(args);
	};
*/
	return (
		<div>
		<FilteredGrid 
			columns={columns} rows={initialRows} 
			renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
			rowKeyGetter={rowKeyGetter}
//			onCellClick={onCellClick}
			onCellContextMenu={handleContextMenu}
			style={{height: 800}}
		/>
		
		<Menu id={MENU_ID}>
		  <Item id="open" onClick={handleItemClick}>open</Item>
		  <Separator />
		  <Item id="change" onClick={handleItemClick}>change</Item>
		  <Item id="delete" onClick={handleItemClick}>delete</Item>
		</Menu>
		
		</div>
	);
}
