import { Component } from 'react';
import { Form, Card } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';

//	what the reporter answers when a system was added, or was there already,
//	or was changed
const added = ["new system added", "system already exists", "system changed"];


//	step 3 of adding a system: what the check of the system answered, and on only where it answered ok
//
// @implements SR_12@1.1.1
export default class CardConnectStatus extends Component {
	constructor(props) {
		super(props);
		this.state = { 
		};
		
		this.onBackConnect = this.onBackConnect.bind(this);
		this.onDoneConnect = this.onDoneConnect.bind(this);
	}
	componentWillMount() {
		//console.log("CardConnectStatus .. componentWillMount");
		console.log(this.props.data);
	}
	onBackConnect() {
		console.log("CardConnectStatus .. onBackConnect");
		
		this.props.onBackConnect();
	}
	onDoneConnect() {
		console.log("CardConnectStatus .. onDoneConnect");
		
		this.props.onDoneConnect();
	}
	render() {
		
		return (
			
			<Card style={{ width: '35rem' }}>
				<Card.Header>step 3 of 4</Card.Header>
				<Card.Body>
					
						<Form>
							<Form.Group controlId="formBasicStatus">
								<Form.Label>{JSON.stringify(this.props.data, null, 4)}</Form.Label>
							</Form.Group>
						</Form>
					
				</Card.Body>
				<Card.Footer className="text-center">
					<button type="submit" className="btn btn-primary float-start" enabled='true' onClick={this.onBackConnect}>back</button>
					
					{/*	next once the system answered ok, to its project, name and keys,
						done once it was added - done was disabled until then, which
						left the card with no way on */}
					{	(this.props.data.status == "ok") ?
					
						<button type="submit" className="btn btn-primary float-end" disabled={false} onClick={this.onDoneConnect}>next</button>
						:
						<button type="submit" className="btn btn-primary float-end" disabled={!added.includes(this.props.data.status)} onClick={this.props.onFinishConnect}>done</button>
					}		
					
				</Card.Footer>
			</Card>

		);
	}
}