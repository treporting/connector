//	the urls this viewer asks, as viewer-trace keeps them

//	the host the page itself came from
//
//	The port is left off when there is none, because "https://host:/api" is not
//	a url. Takes the location rather than reading window, so a test can hand it
//	one. nginx in front of the viewer hands /api on to the reporter.
export function apiBase(location) {
	if (!location.port) {
		return location.protocol + "//" + location.hostname;
	}
	return location.protocol + "//" + location.hostname + ":" + location.port;
}

//	what the api says about its own build
export function versionUrl(base) {
	return base + "/api/v1/version";
}

//	the type and the urls of the system a page lists, for its status band
export function systemUrl(base, systemId) {
	return base + "/api/v1/system?systemId=" + encodeURIComponent(systemId);
}
