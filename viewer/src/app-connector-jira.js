import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';
import { Form, Button, Spinner } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';
import { BsBoxes, BsBuilding, BsListTask, BsSearch, BsTags } from 'react-icons/bs';

import Frame from './components/Frame';
import TableJiraProjects from './components/TableJiraProjects';
import TableJiraVersions from './components/TableJiraVersions';
import TableJiraComponents from './components/TableJiraComponents';
import TableJiraIssues from './components/TableJiraIssues';
import { fetchList, queryOf } from './fetchList';

//	what a jira system holds: its projects, the versions and the components of
//	one, and the issues fixed in a version
//
//	Choosing a project loads its versions and its components, choosing a
//	version its issues.
//
// @implements SR_1@1.2.1, SR_3@1.2.1

const tabs = [
	{ mode: "1", label: "projects", icon: BsBuilding },
	{ mode: "2", label: "versions", icon: BsTags },
	{ mode: "3", label: "components", icon: BsBoxes },
	{ mode: "4", label: "issues", icon: BsListTask },
];

//	per tab: the route, the list it fills, and the choices it needs
const lists = {
	"1": { route: "projects", key: "projects", needs: [] },
	"2": { route: "versions", key: "versions", needs: ["project"] },
	"3": { route: "components", key: "components", needs: ["project"] },
	"4": { route: "issues", key: "issues", needs: ["project", "version"] },
};

//	an issue as a row: its key, its type, its summary and its last change
function issueRow(issue) {
	const fields = issue.fields || {};
	return {
		key: issue.key,
		type: (fields.issuetype && fields.issuetype.name) || "",
		summary: fields.summary || "",
		updated: fields.updated || "",
	};
}

export default class App extends Component {
	constructor(props) {
		super(props);
		this.state = {
			isLoading: false,
			selectedNavItem: "1",
			selectedSystemId: new URLSearchParams(window.location.search).get('systemId') || "",
			project: "",
			version: "",
			projects: [],
			versions: [],
			components: [],
			issues: [],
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

	//	a choice in the filters, and the lists below it emptied: what they held
	//	belonged to the choice before
	choose(name, value, next) {
		const below = {
			project: { version: "", versions: [], components: [], issues: [] },
			version: { issues: [] },
		}[name];
		this.setState({ [name]: value, ...below }, () => next.forEach((mode) => this.load(mode)));
	}

	//	the list of a tab, with the choices it needs
	async load(mode) {
		const list = lists[mode];
		const missing = list.needs.find((name) => !this.state[name]);
		if (missing) {
			this.setState({ [list.key]: [], error: "choose a " + missing });
			return;
		}
		const parameters = { systemId: this.state.selectedSystemId };
		list.needs.forEach((name) => { parameters[name] = this.state[name]; });
		this.setState({ isLoading: true, error: "" });
		try {
			const { rows, error } = await fetchList("jira/" + list.route, queryOf(parameters));
			if (list.key === "issues") {
				this.setState({ issues: rows.map(issueRow), error });
			} else if (list.key === "components") {
				this.setState({ components: rows.map((c) => ({ ...c, assignee: c.assignee ? c.assignee.displayName : "" })), error });
			} else {
				this.setState({ [list.key]: rows, error });
			}
		} finally {
			this.setState({ isLoading: false });
		}
	}

	select(id, label, value, options, onChange) {
		return (
			<div className="input-group mb-2">
				<label className="input-group-text" htmlFor={id}>{label}</label>
				<select id={id} className="form-select" value={value} onChange={(e) => onChange(e.target.value)}>
					<option value=""></option>
					{options.map((option) => (
						<option key={option.value} value={option.value}>{option.label}</option>
					))}
				</select>
			</div>
		);
	}

	render() {
		const filters = (
			<Form onSubmit={(e) => { e.preventDefault(); this.handleButtonGet(); }}>
				{this.select("jira-project", "project", this.state.project,
					this.state.projects.map((p) => ({ value: p.key, label: p.key + " " + p.name })),
					(value) => this.choose("project", value, ["2", "3"]))}
				{this.select("jira-version", "version", this.state.version,
					this.state.versions.map((v) => ({ value: v.name, label: v.name })),
					(value) => this.choose("version", value, ["4"]))}
			</Form>
		);
		//	type and url filled in by the frame: placing type here alone left
		//	the url out of the band until 2026-12-19
		const items = [
			{ name: "type" },
			{ name: "url" },
			{ name: "project", value: this.state.project },
			{ name: "version", value: this.state.version },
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
				{this.state.selectedNavItem === "1" && <TableJiraProjects initialRows={this.state.projects} />}
				{this.state.selectedNavItem === "2" && <TableJiraVersions initialRows={this.state.versions} />}
				{this.state.selectedNavItem === "3" && <TableJiraComponents initialRows={this.state.components} />}
				{this.state.selectedNavItem === "4" && <TableJiraIssues initialRows={this.state.issues} />}
			</Frame>
		);
	}
}

ReactDOM.createRoot(document.getElementById("root")).render(
	<React.StrictMode>
		<App />
	</React.StrictMode>,
);
