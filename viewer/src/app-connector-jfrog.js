import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';
import { Form, Button, Spinner } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';
import { BsBoxSeam, BsHddStack, BsSearch } from 'react-icons/bs';

import Frame from './components/Frame';
import TableJfrogRepositories from './components/TableJfrogRepositories';
import TableJfrogItems from './components/TableJfrogItems';
import { apiBase } from './urls';

//	what a jfrog system holds: its repositories, and the folders and files of
//	a folder of one of them
//
//	The items are those of one folder, as the reporter asks the system for
//	them: the repository chosen, and below it the path typed - none for the
//	repository itself. A folder opens one level at a time.
//
// @implements SR_2@1.2.1, SR_4@1.2.1

const tabs = [
	{ mode: "1", label: "repositories", icon: BsHddStack },
	{ mode: "2", label: "items", icon: BsBoxSeam },
];

export default class App extends Component {
	constructor(props) {
		super(props);
		this.state = {
			isLoading: false,
			selectedNavItem: "1",
			selectedSystemId: new URLSearchParams(window.location.search).get('systemId') || "",
			selectedRepository: "",
			selectedPath: "",
			repositories: [],
			items: [],
			error: "",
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

	//	the tab's own list: the repositories, or the items of the folder in
	//	the filter
	async load(mode) {
		let query = "systemId=" + encodeURIComponent(this.state.selectedSystemId);
		let route = "repositories";
		let key = "repositories";
		if (mode === "2") {
			if (!this.state.selectedRepository) {
				this.setState({ items: [], error: "choose a repository" });
				return;
			}
			route = "items";
			key = "items";
			query += "&repository=" + encodeURIComponent(this.state.selectedRepository)
				+ "&path=" + encodeURIComponent(this.state.selectedPath);
		}
		this.setState({ isLoading: true, error: "" });
		try {
			const response = await fetch(apiBase(window.location) + "/api/v1/jfrog/" + route + "?" + query);
			const text = await response.text();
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
					<label className="input-group-text" htmlFor="jfrog-repository">repository</label>
					<select id="jfrog-repository" className="form-select" value={this.state.selectedRepository}
						onChange={(e) => this.setState({ selectedRepository: e.target.value })}>
						<option value=""></option>
						{this.state.repositories.map((repository) => (
							<option key={repository.key} value={repository.key}>{repository.key}</option>
						))}
					</select>
				</div>
				<div className="input-group mb-2">
					<label className="input-group-text" htmlFor="jfrog-path">path</label>
					<input id="jfrog-path" className="form-control" type="text"
						placeholder="e.g. library/1.2.3, none for the repository"
						value={this.state.selectedPath}
						onChange={(e) => this.setState({ selectedPath: e.target.value })} />
				</div>
			</Form>
		);
		//	type and url filled in by the frame: placing type here alone left
		//	the url out of the band until 2026-12-19
		const items = [
			{ name: "type" },
			{ name: "url" },
			{ name: "repository", value: this.state.selectedRepository },
			{ name: "path", value: this.state.selectedPath },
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
				{this.state.selectedNavItem === "1" && <TableJfrogRepositories initialRows={this.state.repositories} />}
				{this.state.selectedNavItem === "2" && <TableJfrogItems initialRows={this.state.items} />}
			</Frame>
		);
	}
}

ReactDOM.createRoot(document.getElementById("root")).render(
	<React.StrictMode>
		<App />
	</React.StrictMode>,
);
