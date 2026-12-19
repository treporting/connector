import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';
import { Form, Button, Spinner } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';
import { BsBuilding, BsFiles, BsSearch } from 'react-icons/bs';

import Frame from './components/Frame';
import TableConfluenceSpaces from './components/TableConfluenceSpaces';
import TableConfluencePages from './components/TableConfluencePages';
import { fetchList, queryOf } from './fetchList';

//	what a confluence system holds: its spaces, and the pages of one, each
//	with its path of page titles from the top of the space
//
//	Choosing a space loads its pages.
//
// @implements SR_1@1.2.1, SR_4@1.2.1

const tabs = [
	{ mode: "1", label: "spaces", icon: BsBuilding },
	{ mode: "2", label: "pages", icon: BsFiles },
];

//	per tab: the route, the list it fills, and the choices it needs
const lists = {
	"1": { route: "spaces", key: "spaces", needs: [] },
	"2": { route: "pages", key: "pages", needs: ["space"] },
};

export default class App extends Component {
	constructor(props) {
		super(props);
		this.state = {
			isLoading: false,
			selectedNavItem: "1",
			selectedSystemId: new URLSearchParams(window.location.search).get('systemId') || "",
			space: "",
			spaces: [],
			pages: [],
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

	//	a choice in the filters, and the pages of the space before emptied
	choose(name, value, next) {
		this.setState({ [name]: value, pages: [] }, () => next.forEach((mode) => this.load(mode)));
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
			const { rows, error } = await fetchList("confluence/" + list.route, queryOf(parameters));
			this.setState({ [list.key]: rows, error });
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
				{this.select("confluence-space", "space", this.state.space,
					this.state.spaces.map((s) => ({ value: s.key, label: s.key + " " + s.name })),
					(value) => this.choose("space", value, ["2"]))}
			</Form>
		);
		//	type and url filled in by the frame: placing type here alone left
		//	the url out of the band until 2026-12-19
		const items = [
			{ name: "type" },
			{ name: "url" },
			{ name: "space", value: this.state.space },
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
				{this.state.selectedNavItem === "1" && <TableConfluenceSpaces initialRows={this.state.spaces} />}
				{this.state.selectedNavItem === "2" && <TableConfluencePages initialRows={this.state.pages} />}
			</Frame>
		);
	}
}

ReactDOM.createRoot(document.getElementById("root")).render(
	<React.StrictMode>
		<App />
	</React.StrictMode>,
);
