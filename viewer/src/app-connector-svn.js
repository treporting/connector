import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';
import { Form, Button, Spinner } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';
import { BsClockHistory, BsFolder2, BsSearch } from 'react-icons/bs';

import Frame from './components/Frame';
import TableSvnEntries from './components/TableSvnEntries';
import TableSvnRevisions from './components/TableSvnRevisions';
import LimitNote from './components/LimitNote';
import { apiBase } from './urls';

//	what an svn system holds: the entries of a folder and its revisions
//
//	A folder has no list to choose from as a repository has, so the filter is the path
//	of the folder, typed: with a / in front in the form the entries show it,
//	from the root of the repository, without one from the url-root of the
//	system. No path: entries are those of the url-root of the system and
//	revisions those of the whole system.
//
//	The band shows the url the reporter read and not the path: a path from
//	the root of the repository behind a url-base below it read as doubled.

//	how many revisions the reporter answers, the newest (GET /svn/revisions)
const revisionsLimit = 100;

const tabs = [
	{ mode: "1", label: "entries", icon: BsFolder2 },
	{ mode: "2", label: "revisions", icon: BsClockHistory },
];

// @implements SR_4@1.2.1, SR_6@2.1.1, SR_13@1.1.1
export default class App extends Component {
	constructor(props) {
		super(props);
		this.state = {
			isLoading: false,
			selectedNavItem: "1",
			selectedSystemId: new URLSearchParams(window.location.search).get('systemId') || "",
			selectedPath: "",
			entries: [],
			revisions: [],
			error: "",
			youngest: "",
			folderUrl: "",
		};
		this.handleSelectNavItem = this.handleSelectNavItem.bind(this);
		this.handleButtonGet = this.handleButtonGet.bind(this);
	}
	componentDidMount() {
		if (this.state.selectedSystemId) {
			this.load("1");
		}
	}
	handleSelectNavItem(mode) {
		this.setState({ selectedNavItem: mode });
		this.load(mode);
	}
	handleButtonGet() {
		this.load(this.state.selectedNavItem);
	}

	//	the tab's own list, for the folder in the filter
	async load(mode) {
		const route = mode === "2" ? "revisions" : "entries";
		const key = mode === "2" ? "revisions" : "entries";
		const query = "systemId=" + encodeURIComponent(this.state.selectedSystemId)
			+ "&path=" + encodeURIComponent(this.state.selectedPath);
		this.setState({ isLoading: true, error: "" });
		try {
			const response = await fetch(apiBase(window.location) + "/api/v1/svn/" + route + "?" + query);
			const text = await response.text();
			//	the revision the system was read at, as the reporter passes it on
			//	and the url it read, url-base, url-root and path put together
			this.setState({
				youngest: response.headers.get("SVN-Youngest-Rev") || "",
				folderUrl: response.headers.get("Content-Location") || "",
			});
			if (!response.ok) {
				//	the reporter says why: {"error": ...}, or the text of it
				let why = text;
				try {
					why = JSON.parse(text).error || text;
				} catch {
					//	not json, so the text is the reason
				}
				this.setState({ [key]: [], error: why });
				return;
			}
			let json = null;
			try {
				json = JSON.parse(text);
			} catch {
				//	"no system", which is text and not a list
				this.setState({ [key]: [], error: text });
				return;
			}
			this.setState({ [key]: Array.isArray(json) ? json : [] });
		} finally {
			this.setState({ isLoading: false });
		}
	}

	render() {
		const filters = (
			<Form onSubmit={(e) => { e.preventDefault(); this.handleButtonGet(); }}>
				<div className="input-group mb-2">
					<label className="input-group-text" htmlFor="svn-path">path</label>
					<input id="svn-path" className="form-control" type="text"
						placeholder="e.g. build, or /subversion/branches"
						value={this.state.selectedPath}
						onChange={(e) => this.setState({ selectedPath: e.target.value })} />
				</div>
			</Form>
		);
		const items = [
			{ name: "type" },
			{ name: "revision", value: this.state.youngest },
			{ name: "url", value: this.state.folderUrl || undefined },
		];
		const tools = (
			<Button size="sm" variant="light" title="get" onClick={this.handleButtonGet} className="me-2">
				{this.state.isLoading ? <Spinner size="sm" animation="grow" /> : <BsSearch />}
			</Button>
		);

		return (
			<Frame tabs={tabs} chosen={this.state.selectedNavItem} onPick={this.handleSelectNavItem}
				filters={filters} items={items} tools={tools}>
				{this.state.error && (
					<div style={{ color: '#dc3545', padding: '0.5rem 1rem' }}>{this.state.error}</div>
				)}
				{this.state.selectedNavItem === "1" && <TableSvnEntries initialRows={this.state.entries} />}
				{this.state.selectedNavItem === "2" && (
					<>
						<LimitNote count={this.state.revisions.length} limit={revisionsLimit} what="revisions" holder="system or folder" />
						<TableSvnRevisions initialRows={this.state.revisions} />
					</>
				)}
			</Frame>
		);
	}
}

ReactDOM.createRoot(document.getElementById("root")).render(
	<React.StrictMode>
		<App />
	</React.StrictMode>,
);
