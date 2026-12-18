import { useState } from 'react';
import { Form, Card } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';

//	step 4 of adding a system, after it answered: the project, the name and
//	the keys, and the button that adds it
//
//	A system carried all three and none could be entered: project and name
//	stood at the "SVN" the page starts with, whatever was added - a github
//	system was listed with project SVN - and keys stayed empty. They are
//	entered here, and each stays empty unless it is.
//
// @implements SR_9@1.1.1
export default function CardConnectDetails({ msgDetails, onBackDetails, onNextDetails }) {

	const [details, setDetails] = useState({
		project: msgDetails.project || '',
		name: msgDetails.name || '',
		keys: msgDetails.keys || '',
	});
	const change = (field) => (event) => setDetails({ ...details, [field]: event.target.value });

	return (
		<Card style={{ width: '35rem' }}>
			<Card.Header>step 4 of 4</Card.Header>
			<Card.Body>
				<Form onSubmit={(e) => e.preventDefault()}>
					<Form.Group>
						<Form.Label htmlFor="formProject">project</Form.Label>
						<Form.Control type="text" value={details.project} id="formProject" onChange={change('project')} />
					</Form.Group>
					<Form.Group>
						<Form.Label htmlFor="formSystemName">name</Form.Label>
						<Form.Control type="text" value={details.name} id="formSystemName" onChange={change('name')} />
					</Form.Group>
					<Form.Group>
						<Form.Label htmlFor="formKeys">keys</Form.Label>
						<Form.Control type="text" value={details.keys} id="formKeys" onChange={change('keys')} />
					</Form.Group>
				</Form>
			</Card.Body>
			<Card.Footer className="text-center">
				<button type="button" className="btn btn-primary float-start" onClick={() => onBackDetails(details)}>back</button>
				<button type="button" className="btn btn-primary float-end" onClick={() => onNextDetails(details)}>add</button>
			</Card.Footer>
		</Card>
	);
}
