import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';

import { Container, Row, Col } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';
import Frame from './components/Frame';
import { BsListUl, BsPlusSquare } from 'react-icons/bs';
//import * as openpgp from 'openpgp/dist/openpgp.min.js';
import * as openpgp from 'openpgp'
import ReactCardFlip from 'react-card-flip';

//import './TableSystemsContextMenu.css';	// for context-menu
import TableSystems from './components/TableSystems';

import CardConnectSystem from './components/CardConnectSystem';
import CardConnectCredentials from './components/CardConnectCredentials';
import CardConnectDetails from './components/CardConnectDetails';
import CardConnectStatus from './components/CardConnectStatus';
import { apiBase } from './urls';

//
// POST data -to-> backend
// https://stackoverflow.com/questions/45628770/golang-gin-parse-json-from-gin-context
//
// passing data from child -to-> parent
// https://www.pluralsight.com/guides/how-to-pass-json-object-from-child-component-to-parent-component
//
// encryption using PGP
// api = https://openpgpjs.org/
// example = https://stackoverflow.com/questions/59903742/golang-decrypt-pgp-from-openpgp-js
//
// the example is using binary data as input, here we are using plain text with armor=true
//

/*	
function stringToUint(string) {
    var string = btoa(unescape(encodeURIComponent(string))),
        charList = string.split(''),
        uintArray = [];
    for (var i = 0; i < charList.length; i++) {
        uintArray.push(charList[i].charCodeAt(0));
    }
    return new Uint8Array(uintArray);
}
function uintToString(uintArray) {
    var encodedString = String.fromCharCode.apply(null, uintArray),
        decodedString = decodeURIComponent(escape(atob(encodedString)));
    return decodedString;
}
*/

// @implements SR_9@1.1.1, SR_10@1.1.1, SR_11@1.1.1, SR_12@1.1.1, SR_14@1.1.1
export default class App extends Component {
	constructor(props) {
		super(props);
		this.state = { 
			isFlipped: false,
			isState: "system",
			msgSystem: { project: "", system: "SVN", name: "", keys: "", urlRoot: "", urlBase: "" },
			msgCredentials: { email: "", username: "", password: "" },
			response: { status: "no yet"},
			//	the number of the system being changed, 0 where one is added
			changing: 0,
			selectedNavItem: 0,
			systems: [],
			isLoading: false,
			//
			//	The passphrase the system list is encrypted with. Entered on
			//	this page, held here and nowhere else - not in localStorage,
			//	not in a cookie, so it is gone when the tab is.
			//
			//	It used to be a literal in this file, which meant it shipped in
			//	settings.js to every visitor. See doc/security.md.
			passphrase: "",
			unlocked: false,
			forbidden: false,
			entered: "",
		};
		
		this.handleSelectNavItem = this.handleSelectNavItem.bind(this);
		this.onNextSystem = this.onNextSystem.bind(this);
		this.onNextCredentials = this.onNextCredentials.bind(this);
		this.onBackCredentials = this.onBackCredentials.bind(this);
		this.onBackConnect = this.onBackConnect.bind(this);
		this.onBackDetails = this.onBackDetails.bind(this);
		this.onNextDetails = this.onNextDetails.bind(this);
		this.onDoneConnect = this.onDoneConnect.bind(this);
		this.onFinishConnect = this.onFinishConnect.bind(this);
		this.sendConnect = this.sendConnect.bind(this);
		this.sendAddSystem = this.sendAddSystem.bind(this);
		this.sendDeleteSystem = this.sendDeleteSystem.bind(this);
		this.onContextMenuChange = this.onContextMenuChange.bind(this);
		this.onContextMenuDelete = this.onContextMenuDelete.bind(this);
		this.onUnlock = this.onUnlock.bind(this);
		
	}
	//
	// The key is checked by using it.
	//
	//	There is nothing here to compare an entry against, and that is the
	//	point: a stored hash or a known value would be back in the bundle. So
	//	the page fetches the system list and tries to decrypt it. If openpgp
	//	returns, the key was right and the list is already in hand; if it
	//	throws, it was not.
	//
	//	This is not authentication. GET /api/v1/systems answers anyone who asks
	//	- curl included - and hands out the same ciphertext. What this gate does
	//	is keep the key out of the delivered javascript and ask for it once;
	//	what still protects the credentials is the key itself.
	//
	async onUnlock(event) {
		event.preventDefault();

		const entered = this.state.entered;
		if (entered === "") {
			return;
		}

		this.setState({ isLoading: true });
		try {
			const json = await this.fetchSystems(entered);
			this.setState({
				passphrase: entered,
				unlocked: true,
				forbidden: false,
				entered: "",
				systems: json === null ? [] : json,
				isLoading: false,
			});
		} catch {
			// wrong key, or nothing to read - either way there is nothing to show
			this.setState({ forbidden: true, unlocked: false, entered: "", isLoading: false });
		}
	}
	componentDidMount() {
		//console.log("App .. componentDidMount");
		//console.log(this.state.message);
	}
	//	the system chosen is changed on the tab that adds one, with what it
	//	was added with; its password is not there to show (SR_10), so the
	//	field is empty, and left empty it keeps the one the reporter holds.
	//	Until 2026-12-19 this only filled in the fields, and the system went
	//	in as a new one, or not at all where one with its name and urls was.
	onContextMenuChange(selectedID) {
		const system = this.state.systems.find((each) => each.id === selectedID);
		if (!system) {
			return;
		}
		this.handleSelectNavItem("2");
		this.setState({
			changing: system.id,
			msgSystem: { project: system.project || "", system: system.system, name: system.name || "", keys: system.keys || "", urlRoot: system.urlRoot || "", urlBase: system.urlBase || "" },
			msgCredentials: { email: system.email || "", username: system.username || "", password: "" },
			response: { status: "no yet" },
		});
	}
	onContextMenuDelete(selectedID) {
		//console.log("App .. onContextMenuDelete .. callback");
		
		this.sendDeleteSystem(selectedID);
	}
	handleSelectNavItem(event) {
		//console.log("select on nav.item = " + event);

		this.setState({selectedNavItem: event});
		
		if (event == 1) {
			this.sendGetSystems();
		} else if (event == 2) {
			//	the tab itself adds a system; a change comes by the menu of
			//	the list, which sets what it changes after this
			this.setState({
				changing: 0,
				msgSystem: { project: "", system: "SVN", name: "", keys: "", urlRoot: "", urlBase: "" },
				msgCredentials: { email: "", username: "", password: "" },
			});
			this.setState({ isFlipped: false });
			this.setState({ isState: "system" });
			this.setState({ isState: { status: "no yet"} });
		}
	}
	onNextSystem(newMessage) {
		//console.log("App .. onNextSystem");
		//console.log(newMessage);
		
		this.setState({ msgSystem: newMessage });
		this.setState({ isState: "credentials" });
		this.setState({ isFlipped: true });
	}	
	onNextCredentials(newMessage) {
		//console.log("App .. onNextCredentials");
		//console.log(newMessage);
		
		this.setState({ msgCredentials: newMessage });
		this.setState({ isState: "connect" });
		this.setState({ isFlipped: false });
		
		this.sendConnect(this.state.msgSystem, this.state.msgCredentials);
	}
	//	the system answered: the project, the name and the keys are entered,
	//	and the system is added with them; the card of the check shows what
	//	the reporter said to it
	onNextDetails(details) {
		const msgSystem = { ...this.state.msgSystem, ...details };
		this.setState({ msgSystem: msgSystem, isState: "connect" });
		this.sendAddSystem(msgSystem, this.state.msgCredentials);
	}
	onBackDetails(details) {
		this.setState({ msgSystem: { ...this.state.msgSystem, ...details }, isState: "connect" });
	}
	onBackCredentials(newMessage) {
		//console.log("App .. onBackCredentials");
		//console.log(newMessage);
		
		this.setState({ msgCredentials: newMessage });
		this.setState({ isState: "system" });
		this.setState({ isFlipped: false });
	}
	onBackConnect() {
		//console.log("App .. onBackConnect");
		
		this.setState({ isState: "system" });
		this.setState({ isFlipped: false });
	}
	//	the system is added: the card back at its start, and the list of the
	//	systems shown, read anew so the new one is in it
	onFinishConnect() {
		this.setState({
			isState: "system",
			isFlipped: false,
			msgSystem: { project: "", system: "SVN", name: "", keys: "", urlRoot: "", urlBase: "" },
			msgCredentials: { email: "", username: "", password: "" },
			response: { status: "no yet" },
			changing: 0,
		});
		this.handleSelectNavItem("1");
	}
	onDoneConnect() {
		//console.log("App .. onDoneConnect");
		
		// the system answered: on to its project, name and keys, which add it
		this.setState({ isState: "details" });
	}
	async sendDeleteSystem(systemId){ 
        //console.log("App .. sendDeleteSystem");
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		var reqUrl = baseUrl + "/systems?systemId=" + systemId;
        //console.log("reqUrl = " + reqUrl);
		
		const settings = {
			method: 'DELETE',
			headers: {
			  'Accept': 'application/json',
			  'Content-Type': 'application/json',
			}
		}

		const response = await fetch(reqUrl, settings);
		if (!response.ok) throw Error(response.message);

		const responseData = await response.json();
		console.log(responseData);
		
		this.sendGetSystems();

    } 
	async sendAddSystem(msgSystem, msgCredentials){ 
        //console.log("App .. sendAddSystem");
		
		var requestData = Object.assign({}, msgSystem, msgCredentials)
		//console.log(requestData);
				//
		// encrypt
		//
		const message = openpgp.Message.fromText(JSON.stringify(requestData));
		var options = {
			message,
			passwords: [this.state.passphrase],
			armor: true
		}
		const encrypted = await openpgp.encrypt(options)
		//console.log("send encrypted ..")
		//console.log(encrypted)


		var baseUrl = apiBase(window.location) + "/api/v1";
		
		//	a system being changed is sent to its number, PATCH; a new one PUT
		const changing = this.state.changing;
		var reqUrl = baseUrl + "/systems" + (changing ? "?systemId=" + changing : "");
        //console.log("reqUrl = " + reqUrl);
		
		const settings = {
			method: changing ? 'PATCH' : 'PUT',
			//body: JSON.stringify(requestData),
			body: encrypted,
			headers: {
			  'Accept': 'application/json',
			  'Content-Type': 'application/json',
			}
		}

		const response = await fetch(reqUrl, settings);
		const responseData = await response.json();
		//	a change refused - its number gone, another kind - says why
		this.setState({ response: response.ok ? responseData : { status: "not changed", reason: responseData.error } });
		this.setState({ isFlipped: true });
    } 
	async sendConnect(msgSystem, msgCredentials){ 
        //console.log("App .. sendConnect");
		
		var requestData = Object.assign({}, msgSystem, msgCredentials)
		//console.log(requestData);
		
		//
		// encrypt
		//
		const message = openpgp.Message.fromText(JSON.stringify(requestData));
		var options = {
			message,
			passwords: [this.state.passphrase],
			armor: true
		}
		const encrypted = await openpgp.encrypt(options)
		//console.log("send encrypted ..")
		//console.log(encrypted)

		/*
		//
		// decrypt
		//
		
		const encryptedMessage = await openpgp.readMessage({
			//binaryMessage: encrypted	// if armor: false
			armoredMessage: encrypted
		});
	
		options = {
			message: encryptedMessage,
			passwords: [this.state.passphrase],
			//format: 'binary'
		}

		const decrypted = await openpgp.decrypt(options)
		//console.log(decrypted.data)
		//console.log(JSON.parse(decrypted.data))
		*/
		
		var baseUrl = apiBase(window.location) + "/api/v1";
		
		//	a system being changed is tested with its password kept where
		//	none is entered
		var reqUrl = baseUrl + "/connect" + (this.state.changing ? "?systemId=" + this.state.changing : "");
        //console.log("reqUrl = " + reqUrl);
		
		const settings = {
			method: 'POST',
			//body: JSON.stringify(requestData),
			body: encrypted,
			headers: {
			  'Accept': 'application/json',
			  'Content-Type': 'application/text',
			}
		}

		const response = await fetch(reqUrl, settings);
		//console.log(response)
		if (!response.ok) throw Error(response.message);

		{
			const responseData = await response.json();
			// show response
			this.setState({ response: responseData });
			this.setState({ isFlipped: true });
		}
    } 
	//
	// Fetch the system list and decrypt it with the given passphrase.
	//
	//	Throws when the key is wrong - openpgp raises on a failed session key -
	//	which is what onUnlock uses as its check. Kept apart from sendGetSystems
	//	so there is exactly one place in this file that decrypts.
	//
	async fetchSystems(passphrase) {

		var baseUrl = apiBase(window.location) + "/api/v1";

		const response = await fetch(baseUrl + "/systems");
		const encrypted = await response.text();

		const encryptedMessage = await openpgp.readMessage({
			armoredMessage: encrypted
		});

		const decrypted = await openpgp.decrypt({
			message: encryptedMessage,
			passwords: [passphrase],
		});

		return JSON.parse(decrypted.data);
	}
	async sendGetSystems(){

		this.setState({ isLoading: true });
		try {
			const json = await this.fetchSystems(this.state.passphrase);
			this.setState({ systems: json === null ? [] : json });
		} catch {
			// the key stopped working, or the reporter stopped answering
			this.setState({ systems: [], forbidden: true, unlocked: false, passphrase: "" });
		}

		this.setState({ isLoading: false });

	}
	render() {
		//console.log("App .. render");

		//
		// Nothing of this page exists before the key does.
		//
		//	The gate is in render rather than around the fetches, so a wrong key
		//	does not leave half a page standing with empty tables.
		//
		//	A wrong key returns here rather than to a dead page: forbidden is
		//	said once, above the same field, and the next attempt costs a
		//	keystroke instead of a reload.
		//
		if (!this.state.unlocked) {
			return (
				<div style={{ padding: "2rem", fontFamily: "sans-serif" }}>
					{this.state.forbidden && (
						<div style={{ marginBottom: "1rem" }}>forbidden</div>
					)}
					<form onSubmit={this.onUnlock}>
						<label htmlFor="passphrase">key</label>
						<br />
						<input
							id="passphrase"
							type="password"
							autoFocus
							autoComplete="off"
							value={this.state.entered}
							onChange={(e) => this.setState({ entered: e.target.value })}
							style={{ marginTop: "0.5rem", marginRight: "0.5rem" }}
						/>
						<button type="submit" disabled={this.state.isLoading}>
							{this.state.isLoading ? "..." : "open"}
						</button>
					</form>
				</div>
			);
		}

		//	the tabs, in Rail - they stood in the navbar until the frame of viewer-trace came here
		const tabs = [
			{ mode: "1", label: "systems", icon: BsListUl },
			{ mode: "2", label: "new/change", icon: BsPlusSquare },
		];

		return (
			
			<Frame tabs={tabs} chosen={this.state.selectedNavItem} onPick={this.handleSelectNavItem}>
						
				
				{ 
					(this.state.selectedNavItem === "1") ? 
						<TableSystems initialRows={this.state.systems} onContextMenuChange={this.onContextMenuChange} onContextMenuDelete={this.onContextMenuDelete} />
					: null 
				}
			
				{ 
					(this.state.selectedNavItem === "2") ? 

						
							<Container>
								<Row className='mt-5' >
									<Col></Col>
									<Col>
										
										{ 
											(this.state.isState === "details") ?

												<CardConnectDetails onBackDetails={this.onBackDetails} onNextDetails={this.onNextDetails} msgDetails={this.state.msgSystem} /> :

											(this.state.isState != "connect") ? 
													
												<ReactCardFlip isFlipped={this.state.isFlipped} flipDirection="horizontal" flipSpeedFrontToBack="0.9">
													
														<CardConnectSystem onNextSystem={this.onNextSystem} msgSystem={this.state.msgSystem} changing={this.state.changing} /> 
													
														<CardConnectCredentials onNextCredentials={this.onNextCredentials} onBackCredentials={this.onBackCredentials} msgCredentials={this.state.msgCredentials} changing={this.state.changing} />
													
												</ReactCardFlip>	:
																
												<CardConnectStatus onBackConnect={this.onBackConnect} onDoneConnect={this.onDoneConnect} onFinishConnect={this.onFinishConnect} data={this.state.response} />
										}
										
									</Col>
									<Col></Col>
								</Row>
							</Container>
						
						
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