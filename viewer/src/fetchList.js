import { apiBase } from './urls';

//	a list the reporter answers for a route of a system, or why there is none
//
//	The reporter answers a list, {"error": ...} with 502 where the system
//	failed, or the text "no system" where systemId names none; each of the
//	last two comes back as the error, the list then empty.
export async function fetchList(route, query) {
	const response = await fetch(apiBase(window.location) + "/api/v1/" + route + "?" + query);
	const text = await response.text();
	if (!response.ok) {
		let why = text;
		try {
			why = JSON.parse(text).error || text;
		} catch {
			//	not json, so the text is the reason
		}
		return { rows: [], error: why };
	}
	try {
		const json = JSON.parse(text);
		return { rows: Array.isArray(json) ? json : [], error: "" };
	} catch {
		return { rows: [], error: text };
	}
}

//	a query of the parameters given, each encoded
export function queryOf(parameters) {
	return Object.entries(parameters)
		.map(([name, value]) => name + "=" + encodeURIComponent(value || ""))
		.join("&");
}
