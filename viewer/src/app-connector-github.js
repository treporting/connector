import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';
import { Form, Button, Spinner } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';
import Frame from './components/Frame';
import { BsArchive, BsBuilding, BsClockHistory, BsCodeSlash, BsDiagram2, BsFiles, BsTag, BsTags } from 'react-icons/bs';

import TableGithubOrganizations from './components/TableGithubOrganizations';
import TableGithubRepositories from './components/TableGithubRepositories';
import TableGithubBranches from './components/TableGithubBranches';
import TableGithubTags from './components/TableGithubTags';
import TableGithubCommits from './components/TableGithubCommits';
import LimitNote from './components/LimitNote';
import TableGithubFiles from './components/TableGithubFiles';

//import { GiHamburgerMenu } from 'react-icons/gi';
//import { BsDownload } from 'react-icons/bs';
import { BsSearch } from 'react-icons/bs';
import { apiBase } from './urls';

//	how many commits of a branch the reporter answers, the newest - the first
//	page of the system (GET /github/commits)
const commitsLimit = 30;

// to stringify int64 .. localizing thousands separators
function replaceInt64(key, value) {
	if (key === "FileSizeDb") {
		return parseInt(value).toLocaleString();
	}
    return value;
}

// @implements SR_1@1.2.1, SR_2@1.2.1, SR_3@1.2.1, SR_4@1.2.1, SR_6@2.1.1, SR_13@1.1.1
export default class App extends Component {
	constructor(props) {
		super(props);
		this.state = { 
			isLoading: false, 
			selectedNavItem: "0",
			selectedSystemId: "",
			selectedOrganization: "",
			selectedRepository: "",
			selectedBranch: "",
			organizations: [],
			repositories: [],
			branches: [],
			tags: [],
			commits: [],
			commitFromBranch: [],	
			commitFromTag: [],
			files: [],
			errors: {},
		};
		
		this.handleSelectNavItem = this.handleSelectNavItem.bind(this);
		this.handleButtonGet = this.handleButtonGet.bind(this);
		this.handleChangeOrganizations = this.handleChangeOrganizations.bind(this);
		this.handleChangeRepositories = this.handleChangeRepositories.bind(this);
		this.handleChangeBranches = this.handleChangeBranches.bind(this);
		this.handleChangeTags = this.handleChangeTags.bind(this);
		this.loadListOfOrganizations = this.loadListOfOrganizations.bind(this);
		this.loadListOfRepositories = this.loadListOfRepositories.bind(this);
		this.loadListOfBranches = this.loadListOfBranches.bind(this);
		this.loadListOfTags = this.loadListOfTags.bind(this);
		this.loadListOfCommits = this.loadListOfCommits.bind(this);
		this.loadCommitFromBranch = this.loadCommitFromBranch.bind(this);
		this.loadCommitFromTag = this.loadCommitFromTag.bind(this);
		this.loadFiles = this.loadFiles.bind(this);
	}
	componentDidMount() {
		//console.log('App .. componentDidMount');
		
	}
	componentWillMount() {
		//console.log("App .. componentWillMount");
		
		const searchParams = new URLSearchParams(window.location.search);
		var systemId = searchParams.get('systemId')
		if (systemId != null) {
			this.loadListOfOrganizations(systemId);
			this.setState({ isLoading: true });
			this.setState(() => ({selectedSystemId: systemId}));	
		}
		
	}
	handleButtonGet() {
		//console.log("App .. handleButtonGet");
		
		//this.loadListOfRepositories(this.state.selectedSystemId, this.state.selectedOrganization);
	}
	handleChangeOrganizations(e) {
		//console.log("App .. handleChangeOrganizations");
		
		var index = e.nativeEvent.target.selectedIndex;
		//var text = e.nativeEvent.target[index].text;
		var value = e.nativeEvent.target[index].value;
		
		this.setState({tags: []});
		this.setState({branches: []});
		this.setState({commits: []});
		this.setState({commitFromBranch: []});
		this.setState({commitFromTag: []});
		this.setState({files: []});
		this.setState({selectedOrganization: value});
		this.loadListOfRepositories(this.state.selectedSystemId, value);
	
	}
	handleChangeRepositories(e) {
		//console.log("App .. handleChangeRepositories");
		
		var index = e.nativeEvent.target.selectedIndex;
		//var text = e.nativeEvent.target[index].text;
		var value = e.nativeEvent.target[index].value;
		    
		this.setState({tags: []});
		this.setState({branches: []});
		this.setState({commits: []});
		this.setState({commitFromBranch: []});
		this.setState({commitFromTag: []});
		this.setState({files: []});
		this.setState({selectedRepository: value});
		this.loadListOfBranches(this.state.selectedSystemId, this.state.selectedOrganization, value);
		this.loadListOfTags(this.state.selectedSystemId, this.state.selectedOrganization, value);
		
	}
	handleChangeBranches(e) {
		//console.log("App .. handleChangeBranches");
		
		var index = e.nativeEvent.target.selectedIndex;
		//var text = e.nativeEvent.target[index].text;
		var value = e.nativeEvent.target[index].value;
		
		this.setState({commits: []});
		this.setState({commitFromBranch: []});
		this.setState({commitFromTag: []});
		this.setState({files: []});
		this.setState({selectedBranch: value});
		
		this.loadListOfCommits(this.state.selectedSystemId, this.state.selectedOrganization, this.state.selectedRepository, value);
		
	}
	handleChangeTags(e) {
		//console.log("App .. handleChangeTags");
		
		var index = e.nativeEvent.target.selectedIndex;
		//var text = e.nativeEvent.target[index].text;
		var value = e.nativeEvent.target[index].value;
		
		this.setState({files: []});
		this.setState({selectedTag: value});
				
		if (this.state.tags.length !== 0) {
			for (var i=0; i < this.state.tags.length; i++) {	
				if (this.state.tags[i].name === value) {					
					this.loadCommitFromTag(this.state.selectedSystemId, this.state.selectedOrganization, this.state.selectedRepository, this.state.tags[i].commit.sha)
					break;
				}
			}
		}
	}
	handleSelectNavItem(event) {
		//console.log("select on nav.item = " + event);
		this.setState({selectedNavItem: event});
	}
	//	the answer of the reporter for a list, or null where it refused the
	//	request: the reason is then kept under the list and shown above the
	//	tables. Until 2026-12-19 a refused list was read as an empty one, and a
	//	system the reporter could not read showed no organization and no word.
	async answer(list, reqUrl) {
		const response = await fetch(reqUrl);
		const text = await response.text();
		let json = null;
		let parsed = true;
		try {
			json = JSON.parse(text);
		} catch {
			parsed = false;
		}
		if (!response.ok || !parsed) {
			const why = (parsed && json && json.error) || text || (response.status + " " + response.statusText);
			this.setState((state) => ({ errors: { ...state.errors, [list]: list + ": " + why } }));
			return null;
		}
		this.setState((state) => ({ errors: { ...state.errors, [list]: "" } }));
		return json;
	}
	async loadListOfOrganizations(systemId) {
		//console.log("App .. loadListOfOrganizations .. systemId = " + systemId);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/organizations?systemId=" + systemId;
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("organizations", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({organizations: json}));
		} else {
			this.setState(() => ({organizations: []}));
		}
		
		this.setState({ isLoading: false });
		
		// loading the repositories for first item in organization
		if (this.state.repositories.length === 0) {
			if (Array.isArray(json) && json.length !== 0) {
				this.setState({selectedOrganization: json[0].login});
				this.loadListOfRepositories(systemId, json[0].login);
			}
		}
	}
	async loadListOfRepositories(systemId, organization) {
		//console.log("App .. loadListOfRepositories .. systemId = " + systemId + ", organization = " + organization);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/repositories?systemId=" + systemId + "&organization=" + organization;
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("repositories", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({repositories: json}));
		} else {
			this.setState(() => ({repositories: []}));
		}
		
		this.setState({ isLoading: false });
		
		// loading the branches for first item in repositories
		if (this.state.branches.length === 0) {
			if (Array.isArray(json) && json.length !== 0) {
				this.setState({selectedRepository: json[0].name});
				this.loadListOfBranches(systemId, organization, json[0].name);
				this.loadListOfTags(systemId, organization, json[0].name);
			}
		}
	}
	async loadListOfBranches(systemId, organization, repository) {
		//console.log("App .. loadListOfBranches .. systemId = " + systemId + ", organization = " + organization + ", repository = " + repository);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/branches?systemId=" + systemId + "&organization=" + organization + "&repository=" + encodeURIComponent(repository);
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("branches", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({branches: json}));
		} else {
			this.setState(() => ({branches: []}));
		}
		
		this.setState({ isLoading: false });
		
		// loading the commits for first item in branches
		if (this.state.commits.length === 0) {
			if (Array.isArray(json) && json.length !== 0) {
				this.setState({selectedBranch: json[0].name});
				this.loadListOfCommits(systemId, organization, repository, json[0].name);
			}
		}
	}
	async loadListOfTags(systemId, organization, repository) {
		//console.log("App .. loadListOfTags .. systemId = " + systemId + ", organization = " + organization + ", repository = " + repository);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/tags?systemId=" + systemId + "&organization=" + organization + "&repository=" + encodeURIComponent(repository);
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("tags", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({tags: json}));
		} else {
			this.setState(() => ({tags: []}));
		}

		// loading the commit for first item in tags
		if (json !== null) {
			if (json.length !== 0) {
				this.setState({selectedTag: json[0].name});
				this.loadCommitFromTag(systemId, organization, repository, json[0].commit.sha)
			}
		}
	}
	async loadListOfCommits(systemId, organization, repository, branch) {
		//console.log("App .. loadListOfCommits .. systemId = " + systemId + ", organization = " + organization + ", repository = " + repository + ", branch = " + branch);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/commits?systemId=" + systemId + "&organization=" + organization + "&repository=" + encodeURIComponent(repository) + "&branch=" + encodeURIComponent(branch);
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("commits", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({commits: json}));
		} else {
			this.setState(() => ({commits: []}));
		}
		
		this.setState({ isLoading: false });
		
		//	the newest commit of the branch, from the list just answered: the
		//	state set above is not there yet - React sets it after this
		//	function, so this.state.commits was still the empty list and the
		//	tab commit of the branch stayed empty
		if (Array.isArray(json) && json.length !== 0) {
			this.loadCommitFromBranch(systemId, organization, repository, json[0].sha)
		}
	}
	async loadCommitFromBranch(systemId, organization, repository, commitID) {
		//console.log("App .. loadCommitFromBranch .. systemId = " + systemId + ", organization = " + organization + ", repository = " + repository + ", commitID = " + commitID);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/commit?systemId=" + systemId + "&organization=" + organization + "&repository=" + encodeURIComponent(repository) + "&commitID=" + encodeURIComponent(commitID);
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("commit of the branch", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({commitFromBranch: json}));
		} else {
			this.setState(() => ({commitFromBranch: []}));
		}
		
		this.setState({ isLoading: false });
	}
	async loadCommitFromTag(systemId, organization, repository, commitID) {
		//console.log("App .. loadCommitFromTag .. systemId = " + systemId + ", organization = " + organization + ", repository = " + repository + ", commitID = " + commitID);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/commit?systemId=" + systemId + "&organization=" + organization + "&repository=" + encodeURIComponent(repository) + "&commitID=" + encodeURIComponent(commitID);
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("commit of the tag", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({commitFromTag: json}));
		} else {
			this.setState(() => ({commitFromTag: []}));
		}
		
		this.setState({ isLoading: false });
		
		// loading the files
		if (json !== null) {
			if (json.length !== 0) {
				this.loadFiles(systemId, organization, repository, json.commit.tree.sha)
			}
		}
	}
	async loadFiles(systemId, organization, repository, treeID) {
		//console.log("App .. loadFiles .. systemId = " + systemId + ", organization = " + organization + ", repository = " + repository + ", treeID = " + treeID);
		this.setState({ isLoading: true });
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/github/files?systemId=" + systemId + "&organization=" + organization + "&repository=" + encodeURIComponent(repository) + "&treeID=" + encodeURIComponent(treeID);
		//console.log("reqUrl = " + reqUrl);
		
		const json = await this.answer("files", reqUrl);
		//console.log(json);
		
		if (json != null) {
			this.setState(() => ({files: json.tree}));
		} else {
			this.setState(() => ({files: []}));
		}
		
		this.setState({ isLoading: false });
	}
	render() {
		const { organizations, repositories, branches, tags } = this.state;

		let organizationsList = organizations.length > 0 && organizations.map((item, i) => {
			return (
				<option key={i} value={item.login}>{item.login}</option> 
			)
		}, this);
		
		let repositoriesList = repositories.length > 0 && repositories.map((item, i) => {
			return (
				<option key={i} value={item.name}>{item.name}</option> 
			)
		}, this);
		
		let branchesList = branches.length > 0 && branches.map((item, i) => {
			return (
				<option key={i} value={item.name}>{item.name}</option> 
			)
		}, this);
		
		let tagsList = tags.length > 0 && tags.map((item, i) => {
			return (
				<option key={i} value={item.name}>{item.name}</option> 
			)
		}, this);
		
		//	the tabs, in Rail - they stood in the navbar until the frame of viewer-trace came here
		const tabs = [
			{ mode: "1", label: "organizations", icon: BsBuilding },
			{ mode: "2", label: "repositories", icon: BsArchive },
			{ mode: "6", label: "branches", icon: BsDiagram2 },
			{ mode: "7", label: "commits", icon: BsClockHistory },
			{ mode: "8", label: "commit of the branch", icon: BsCodeSlash },
			{ mode: "3", label: "tags", icon: BsTags },
			{ mode: "4", label: "commit of the tag", icon: BsTag },
			{ mode: "5", label: "files", icon: BsFiles },
		];

		//	the selects, in the panel on the right
		const filters = (
			<div>
			<Form inline="true">
						<div className="input-group mb-2">
						  <div className="input-group-prepend">
							<label className="input-group-text" >organizations</label>
						  </div>
						  <select className="form-select" id="inputGroupSelect01" value={this.state.selectedOrganization || ""} onChange={this.handleChangeOrganizations} >
							{organizationsList}
						  </select>
						</div>
					</Form>
			<Form inline="true">
						<div className="input-group mb-2">
						  <div className="input-group-prepend">
							<label className="input-group-text" >repositories</label>
						  </div>
						  <select className="form-select" id="inputGroupSelect02" value={this.state.selectedRepository || ""} onChange={this.handleChangeRepositories} >
							{repositoriesList}
						  </select>
						</div>
					</Form>
			<Form inline="true">
						<div className="input-group mb-2">
						  <div className="input-group-prepend">
							<label className="input-group-text" >branches</label>
						  </div>
						  <select className="form-select" id="inputGroupSelect03" value={this.state.selectedBranch || ""} onChange={this.handleChangeBranches} >
							{branchesList}
						  </select>
						</div>
					</Form>
			<Form inline="true">
						<div className="input-group mb-2">
						  <div className="input-group-prepend">
							<label className="input-group-text" >tags</label>
						  </div>
						  <select className="form-select" id="inputGroupSelect04" value={this.state.selectedTag || ""} onChange={this.handleChangeTags} >
							{tagsList}
						  </select>
						</div>
					</Form>
			</div>
		);

		//	what the selects are set to, in the band - the panel is shut most of the time
		const items = [
			{ name: "organization", value: this.state.selectedOrganization },
			{ name: "repository", value: this.state.selectedRepository },
			{ name: "branch", value: this.state.selectedBranch },
			{ name: "tag", value: this.state.selectedTag },
		];

		const tools = (
			<>
			<Form inline="true">
						<div className="input-group me-sm-2">
							<Button size="sm" variant="light" disabled={true}>
								{this.state.isLoading ? 
									<Spinner size="sm" animation="grow" /> : 
									<BsSearch />
								} 
							</Button>
						</div>
					</Form>
			</>
		);

		return (
		
			<Frame tabs={tabs} chosen={this.state.selectedNavItem} onPick={this.handleSelectNavItem} filters={filters} items={items} tools={tools}>
			{Object.values(this.state.errors).filter((why) => why).map((why) => (
				<div key={why} style={{ color: '#dc3545', padding: '0.5rem 1rem' }}>{why}</div>
			))}
					
			
			{ 
				(this.state.selectedNavItem === "1") ? 
					<TableGithubOrganizations initialRows={this.state.organizations} /> 
				: 
					null 
			}
			{ 
				(this.state.selectedNavItem === "2") ? 
					<TableGithubRepositories initialRows={this.state.repositories} /> 
				: 
					null 
			}
			{ 
				(this.state.selectedNavItem === "3") ? 
					<TableGithubTags initialRows={this.state.tags} /> 
				: 
					null 
			}
			{ 
				(this.state.selectedNavItem === "4") ? 
					<pre>{JSON.stringify(this.state.commitFromTag, replaceInt64, 4)}</pre> 
				: 
					null 
			}			{ 
				(this.state.selectedNavItem === "5") ? 
					<TableGithubFiles initialRows={this.state.files} /> 
				: 
					null 
			}
			{ 
				(this.state.selectedNavItem === "6") ? 
					<TableGithubBranches initialRows={this.state.branches} /> 
				: 
					null 
			}
			{ 
				(this.state.selectedNavItem === "7") ? 
					<>
						<LimitNote count={this.state.commits.length} limit={commitsLimit} what="commits" holder="branch" />
						<TableGithubCommits initialRows={this.state.commits} />
					</>
				: 
					null 
			}
			{ 
				(this.state.selectedNavItem === "8") ? 
					<pre>{JSON.stringify(this.state.commitFromBranch, replaceInt64, 4)}</pre> 
				: 
					null 
			}
		</Frame>
			
		);
	}
}

// react v18
ReactDOM.createRoot(
  document.getElementById("root"),
)
.render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);

/* take out because of missing space
			{ 
				(this.state.selectedNavItem === "4") ? 
					(this.state.tags) ? 
						<TableGithubTags initialRows={this.state.tags} /> : 
							<p>no data</p> : 
					null 
			}
*/			