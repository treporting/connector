import { Component } from 'react';
import { Form, Card } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';

// set default value on select
// https://github.com/react-bootstrap/react-bootstrap/issues/2091
//

//	the hints under the two urls, for the system chosen: where there is one,
//	a public system that answers without a user or a password
//
//	Read off the system in render, not kept in the state: the state was set
//	only when the select changed, so a card built anew - after "back" from
//	the status - showed the hints of SVN beside a GITHUB still chosen.
const hints = {
	SVN: { urlBase: "e.g. https://svn.apache.org/repos/asf/", urlRoot: "e.g. subversion/trunk" },
	GITHUB: { urlBase: "e.g. https://api.github.com", urlRoot: "e.g. /api/v3 for GitHub Enterprise" },
	JFROG: { urlBase: "e.g. https://releases.jfrog.io", urlRoot: "e.g. /artifactory" },
	BITBUCKET: { urlBase: "e.g. https://bitbucket.software.geant.org, or https://api.bitbucket.org for Bitbucket Cloud", urlRoot: "/rest/api/1.0 for a Data Center, /2.0 for Bitbucket Cloud" },
	CONFLUENCE: { urlBase: "e.g. https://cwiki.apache.org/confluence, or https://<site>.atlassian.net/wiki for Confluence Cloud", urlRoot: "none" },
	JIRA: { urlBase: "e.g. https://issues.apache.org/jira, or https://<site>.atlassian.net for Jira Cloud", urlRoot: "none" },
};


//	step 1 of adding a system: its kind and its urls
//
// @implements SR_9@1.1.1, SR_14@1.1.1
export default class CardConnectSystem extends Component {
	constructor(props) {
		super(props);
		this.state = { 
			msgSystem: { project: "", system: "", name: "", urlRoot: "", urlBase: "" }
		};
		
		this.onNextSystem = this.onNextSystem.bind(this);
		this.onChangeSystem = this.onChangeSystem.bind(this);
		this.onChangeUrlRoot = this.onChangeUrlRoot.bind(this);
		this.onChangeUrlBase = this.onChangeUrlBase.bind(this);
	}
	componentWillMount() {
		//console.log("CardConnectSystem .. componentWillMount");
		//console.log(this.props.msgSystem);
		
		this.setState({ msgSystem: this.props.msgSystem });
	}
	onNextSystem() {
		//console.log("CardConnectSystem .. onNextSystem");
		//console.log(this.state.msgSystem);
		
		this.props.onNextSystem(this.state.msgSystem);
	}
	onChangeSystem(e) {
		var index = e.nativeEvent.target.selectedIndex;
		var text = e.nativeEvent.target[index].text;
		let newMessage = this.state.msgSystem;
		newMessage.system = text;
		
		this.setState({ msgSystem: newMessage });
		
	}
	onChangeUrlRoot(event) {
		let newUrl = event.target.value;
		let newMessage = this.state.msgSystem;
		newMessage.urlRoot = newUrl;
		this.setState({ msgSystem: newMessage });
	}
	onChangeUrlBase(event) {
		let newUrl = event.target.value;
		let newMessage = this.state.msgSystem;
		newMessage.urlBase = newUrl;
		this.setState({ msgSystem: newMessage });
	}
	render() {
		//console.log(this.state.msgSystem);
		return (
			
			<Card style={{ width: '35rem' }}>
				<Card.Header>{this.props.changing ? "change system " + this.props.changing + ": " : ""}step 1 of 4</Card.Header>
				<Card.Body>
					
						<Form>
							<Form.Group>
								<Form.Label>system</Form.Label>
								<Form.Control as="select" className="my-1 me-sm-2" defaultValue={this.state.msgSystem.system} id="formSystem" onChange={this.onChangeSystem} disabled={!!this.props.changing} >
									<option value="SVN">SVN</option>
									<option value="GITHUB">GITHUB</option>
									<option value="JFROG">JFROG</option>
									<option value="BITBUCKET">BITBUCKET</option>
									<option value="CONFLUENCE">CONFLUENCE</option>
									<option value="JIRA">JIRA</option>
								</Form.Control>
								{this.props.changing ? <Form.Text className="text-muted">the kind of a system stays as it was added</Form.Text> : null}
							</Form.Group>
							
							<Form.Group>
								<Form.Label>url-base</Form.Label>
								<Form.Control type="text" value={this.state.msgSystem.urlBase} id="formUrlBase" onChange={this.onChangeUrlBase} />
								<Form.Text className="text-muted">{(hints[this.state.msgSystem.system] || {}).urlBase}</Form.Text>
							</Form.Group>
							
							<Form.Group>
								<Form.Label>url-root</Form.Label>
								<Form.Control type="text" value={this.state.msgSystem.urlRoot} id="formUrlRoot" onChange={this.onChangeUrlRoot} />
								<Form.Text className="text-muted">{(hints[this.state.msgSystem.system] || {}).urlRoot}</Form.Text>
								
							</Form.Group>
						</Form>
					
				</Card.Body>
				<Card.Footer className="text-center">
					<button type="submit" className="btn btn-primary float-end" onClick={this.onNextSystem}>next</button>
				</Card.Footer>
			</Card>

		);
	}
}