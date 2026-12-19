import { Component } from 'react';
import { Form, Card } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';


//	step 2 of adding a system: its access
//
// @implements SR_9@1.1.1, SR_14@1.1.1
export default class CardConnectCredentials extends Component {
	constructor(props) {
		super(props);
		this.state = { 
			msgCredentials: {email: "", username: "", password: ""}
		};
		
		this.onBackCredentials = this.onBackCredentials.bind(this);
		this.onNextCredentials = this.onNextCredentials.bind(this);
		this.onChangeEmail = this.onChangeEmail.bind(this);
		this.onChangeUsername = this.onChangeUsername.bind(this);
		this.onChangePassword = this.onChangePassword.bind(this);
	}
	componentWillMount() {
		//console.log("CardConnectCredentials .. componentWillMount");
		//console.log(this.props.msgCredentials);
		
		this.setState({ msgCredentials: this.props.msgCredentials });
	}
	onBackCredentials() {
		//console.log("CardConnectCredentials .. onBackCredentials");
		//console.log(this.state.msgCredentials);
		
		this.props.onBackCredentials(this.state.msgCredentials);
	}
	onNextCredentials() {
		//console.log("CardConnectCredentials .. onNextCredentials");
		//console.log(this.state.msgCredentials);
		
		this.props.onNextCredentials(this.state.msgCredentials);
	}
	onChangeEmail(event) {
		let newEmail = event.target.value;
		let newMessage = this.state.msgCredentials;
		newMessage.email = newEmail;
		this.setState({ msgCredentials: newMessage });
	}
	onChangeUsername(event) {
		let newUsername = event.target.value;
		let newMessage = this.state.msgCredentials;
		newMessage.username = newUsername;
		this.setState({ msgCredentials: newMessage });
	}
	onChangePassword(event) {
		let newPassword = event.target.value;
		let newMessage = this.state.msgCredentials;
		newMessage.password = newPassword
		this.setState({ msgCredentials: newMessage });
	}
	render() {

		return (			
			<Card style={{ width: '35rem' }}>
				<Card.Header>step 2 of 4</Card.Header>
				<Card.Body>
					
						<Form>
							<Form.Group>
								<Form.Label>email</Form.Label>
								<Form.Control type="email" value={this.state.msgCredentials.email} id="formEmail" onChange={this.onChangeEmail} />
							</Form.Group>	
							
							<Form.Group>	
								<Form.Label>user name</Form.Label>
								<Form.Control type="text" value={this.state.msgCredentials.username} id="formName" onChange={this.onChangeUsername} autoComplete="username"  />
							</Form.Group>	
							
							<Form.Group>
								<Form.Label>password</Form.Label>
								<Form.Control type="password" value={this.state.msgCredentials.password} id="formPassword" onChange={this.onChangePassword} autoComplete="current-password" />
								<Form.Text className="text-muted">
									{this.props.changing ? "Leave it empty to keep the password the system has. " : ""}We'll never share your credentials with anyone else.
								</Form.Text>
								
							</Form.Group>	
						</Form>
					
				</Card.Body>
				<Card.Footer className="text-center">
					<button type="submit" className="btn btn-primary float-start" onClick={this.onBackCredentials}>back</button>
					<button type="submit" className="btn btn-primary float-end" onClick={this.onNextCredentials}>next</button>
				</Card.Footer>
			</Card>

		);
	}
}