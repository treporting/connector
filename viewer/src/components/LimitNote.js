//	the line above a list of revisions that ends at the limit of the reporter
//
//	The reporter answers the newest revisions only, up to a limit of its
//	route. A list that holds as many as the limit may hold more, and the table
//	alone cannot tell 30 commits from a branch that holds exactly 30; fewer
//	than the limit are all there are, and need no line.
//
// @implements SR_13@1.1.1
export default function LimitNote({ count, limit, what, holder }) {
	if (!limit || count < limit) {
		return null;
	}
	return (
		<div style={{ color: '#6c757d', padding: '0.5rem 1rem' }}>
			the newest {limit} {what} - the {holder} may hold more
		</div>
	);
}
