import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';
import { Form, Button, Spinner } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';
import { BsArchive, BsBuilding, BsClockHistory, BsDiagram2, BsFiles, BsSearch, BsTags } from 'react-icons/bs';

import Frame from './components/Frame';
import TableBitbucketProjects from './components/TableBitbucketProjects';
import TableBitbucketRepositories from './components/TableBitbucketRepositories';
import TableBitbucketBranches from './components/TableBitbucketBranches';
import TableBitbucketTags from './components/TableBitbucketTags';
import TableBitbucketCommits from './components/TableBitbucketCommits';
import TableBitbucketChanges from './components/TableBitbucketChanges';
import LimitNote from './components/LimitNote';
import { fetchList, queryOf } from './fetchList';

//	what a bitbucket system holds: its projects - the workspaces of bitbucket
//	cloud - the repositories of one, the branches and the tags of a
//	repository, the commits of a branch and the files a commit changed
//
//	Each choice in the filters loads the list below it, so the next select
//	offers what the system holds; the tab shows the list of its level.
//
// @implements SR_1@1.2.1, SR_2@1.2.1, SR_3@1.2.1, SR_6@2.1.1, SR_13@1.1.1

//	how many commits of a branch the reporter answers, the newest
//	(GET /bitbucket/commits)
const commitsLimit = 100;

const tabs = [
	{ mode: "1", label: "projects", icon: BsBuilding },
	{ mode: "2", label: "repositories", icon: BsArchive },
	{ mode: "3", label: "branches", icon: BsDiagram2 },
	{ mode: "4", label: "tags", icon: BsTags },
	{ mode: "5", label: "commits", icon: BsClockHistory },
	{ mode: "6", label: "commit", icon: BsFiles },
];

//	per tab: the route, the list it fills, and the choices it needs
const lists = {
	"1": { route: "projects", key: "projects", needs: [] },
	"2": { route: "repositories", key: "repositories", needs: ["project"] },
	"3": { route: "branches", key: "branches", needs: ["project", "repository"] },
	"4": { route: "tags", key: "tags", needs: ["project", "repository"] },
	"5": { route: "commits", key: "commits", needs: ["project", "repository", "branch"] },
	"6": { route: "commit", key: "changes", needs: ["project", "repository", "commitID"] },
};

//	a commit as a row: its author and its date
function commitRow(commit) {
	return {
		id: commit.id,
		displayId: commit.displayId,
		author: (commit.author && (commit.author.displayName || commit.author.name)) || "",
		date: commit.authorTimestamp ? new Date(commit.authorTimestamp).toISOString() : "",
		message: commit.message,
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
			repository: "",
			branch: "",
			commitID: "",
			projects: [],
			repositories: [],
			branches: [],
			tags: [],
			commits: [],
			changes: [],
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
			project: { repository: "", branch: "", commitID: "", repositories: [], branches: [], tags: [], commits: [], changes: [] },
			repository: { branch: "", commitID: "", branches: [], tags: [], commits: [], changes: [] },
			branch: { commitID: "", commits: [], changes: [] },
			commitID: { changes: [] },
		}[name];
		this.setState({ [name]: value, ...below }, () => next.forEach((mode) => this.load(mode)));
	}

	//	the list of a tab, with the choices it needs
	async load(mode) {
		const list = lists[mode];
		const missing = list.needs.find((name) => !this.state[name]);
		if (missing) {
			this.setState({ [list.key]: [], error: "choose a " + (missing === "commitID" ? "commit" : missing) });
			return;
		}
		const parameters = { systemId: this.state.selectedSystemId };
		list.needs.forEach((name) => { parameters[name] = this.state[name]; });
		this.setState({ isLoading: true, error: "" });
		try {
			const { rows, error } = await fetchList("bitbucket/" + list.route, queryOf(parameters));
			if (list.key === "changes") {
				this.setState({ changes: rows.map((change) => ({ path: change.path.toString, type: change.type })), error });
			} else if (list.key === "commits") {
				this.setState({ commits: rows.map(commitRow), error });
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
				{this.select("bitbucket-project", "project", this.state.project,
					this.state.projects.map((p) => ({ value: p.key, label: p.key })),
					(value) => this.choose("project", value, ["2"]))}
				{this.select("bitbucket-repository", "repository", this.state.repository,
					this.state.repositories.map((r) => ({ value: r.slug, label: r.slug })),
					(value) => this.choose("repository", value, ["3", "4"]))}
				{this.select("bitbucket-branch", "branch", this.state.branch,
					this.state.branches.map((b) => ({ value: b.displayId, label: b.displayId })),
					(value) => this.choose("branch", value, ["5"]))}
				{this.select("bitbucket-commit", "commit", this.state.commitID,
					this.state.commits.map((c) => ({ value: c.id, label: c.displayId + " " + (c.message || "").slice(0, 40) })),
					(value) => this.choose("commitID", value, ["6"]))}
			</Form>
		);
		//	type and url filled in by the frame: placing type here alone left
		//	the url out of the band until 2026-12-19
		const items = [
			{ name: "type" },
			{ name: "url" },
			{ name: "project", value: this.state.project },
			{ name: "repository", value: this.state.repository },
			{ name: "branch", value: this.state.branch },
			{ name: "commit", value: this.state.commitID },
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
				{this.state.selectedNavItem === "1" && <TableBitbucketProjects initialRows={this.state.projects} />}
				{this.state.selectedNavItem === "2" && <TableBitbucketRepositories initialRows={this.state.repositories} />}
				{this.state.selectedNavItem === "3" && <TableBitbucketBranches initialRows={this.state.branches} />}
				{this.state.selectedNavItem === "4" && <TableBitbucketTags initialRows={this.state.tags} />}
				{this.state.selectedNavItem === "5" && (
					<>
						<LimitNote count={this.state.commits.length} limit={commitsLimit} what="commits" holder="branch" />
						<TableBitbucketCommits initialRows={this.state.commits} />
					</>
				)}
				{this.state.selectedNavItem === "6" && <TableBitbucketChanges initialRows={this.state.changes} />}
			</Frame>
		);
	}
}

ReactDOM.createRoot(document.getElementById("root")).render(
	<React.StrictMode>
		<App />
	</React.StrictMode>,
);
