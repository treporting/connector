import { useCallback, useEffect, useRef, useState } from 'react';
import { Navbar, Button, Offcanvas } from 'react-bootstrap';
import { BsMenuButton, BsXLg } from 'react-icons/bs';

import Rail from './Rail';
import StatusBar from './StatusBar';
import BuildMark from './BuildMark';
import { TableRoom } from './FilteredGrid';
import { versionOf } from '../version';
import { apiBase, systemUrl, versionUrl } from '../urls';

//	the frame of every page of this viewer, as viewer-trace draws its own
//
//	The tabs in a band along the left edge, the filters in a panel that opens
//	from the right, and a band along the bottom that says what the filters are
//	set to - the panel is shut most of the time, so nothing else says it. The
//	build stands at the left end of that band.
//
//	One component and not six copies: the six pages of this viewer each had a
//	navbar of their own, with the tabs, the selects and a version written in by
//	hand. A page now hands its tabs, its filters and the values of its band in,
//	and the frame keeps the measuring, the panel and the version in one place.
//
//	tabs     [{ mode, label, icon }], as Rail takes them
//	chosen   the mode of the tab in view
//	onPick   called with the mode of a tab picked
//	filters  what the panel holds; without it there is no panel and no button
//	items    [{ name, value }], the values of the band - the filters, and
//	         nothing a tab already shows; the frame puts the type and the
//	         url of the system before them, or where the page places them
//	tools    what stands at the right of the navbar, e.g. the spinner
//
//	The build counter, which webpack writes in. "unknown" where it wrote none.
/* global VIEWER_BUILD */
const viewerBuild = VIEWER_BUILD;

const railWidth = '3.4rem';

export default function Frame({ tabs, chosen, onPick, filters, items, tools, children }) {

	//	the heights Rail begins and ends on: the navbar's and the band's, both
	//	measured, since both grow - the band when its values wrap
	const navbarRef = useRef(null);
	const statusRef = useRef(null);
	const [navbarHeight, setNavbarHeight] = useState(56);
	const [statusHeight, setStatusHeight] = useState(0);

	const measure = useCallback(() => {
		if (navbarRef.current && navbarRef.current.offsetHeight > 0) {
			setNavbarHeight(navbarRef.current.offsetHeight);
		}
		if (statusRef.current && statusRef.current.offsetHeight > 0) {
			setStatusHeight(statusRef.current.offsetHeight);
		}
	}, []);

	useEffect(() => {
		measure();
		if (typeof ResizeObserver !== 'function') {
			window.addEventListener('resize', measure);
			return () => window.removeEventListener('resize', measure);
		}
		const watch = new ResizeObserver(measure);
		[navbarRef.current, statusRef.current].forEach((el) => el && watch.observe(el));
		return () => watch.disconnect();
	}, [measure]);

	//	what the api says of its own build; nothing where it does not answer
	const [api, setApi] = useState({ revision: '', built: '' });
	useEffect(() => {
		let gone = false;
		fetch(versionUrl(apiBase(window.location)))
			.then((response) => (response.ok ? response.json() : null))
			.then((json) => {
				if (json && !gone) {
					setApi({ revision: json.revision || '', built: json.built || '' });
				}
			})
			.catch(() => {
				//	no version, no identification - nothing else depends on it
			});
		return () => { gone = true; };
	}, []);

	//	the system the page lists, by its type and its url: the page has only
	//	its number, from ?systemId=, and a number tells the user nothing
	const [system, setSystem] = useState(null);
	useEffect(() => {
		const systemId = new URLSearchParams(window.location.search).get('systemId');
		if (!systemId) {
			return undefined;
		}
		let gone = false;
		fetch(systemUrl(apiBase(window.location), systemId))
			.then((response) => (response.ok ? response.json() : null))
			.then((json) => {
				if (!gone) {
					setSystem(json || { system: 'system ' + systemId + ' unknown' });
				}
			})
			.catch(() => {
				//	no answer: the band goes without the system
			});
		return () => { gone = true; };
	}, []);
	//	type and url come first, unless the page places them itself among its
	//	items, as { name: 'type' } and { name: 'url' }; a value it gives them
	//	is kept, e.g. the url of the folder it read
	const own = system ? { type: system.system, url: (system.urlBase || '') + (system.urlRoot || '') } : {};
	const given = items || [];
	const band = given.some((entry) => entry.name in own)
		? given.map((entry) => (entry.name in own && entry.value === undefined ? { ...entry, value: own[entry.name] } : entry))
		: [...Object.entries(own).map(([name, value]) => ({ name, value })), ...given];

	//	the height of the window, for the room a table has between the bands
	const [viewport, setViewport] = useState(window.innerHeight);
	useEffect(() => {
		const follow = () => setViewport(window.innerHeight);
		window.addEventListener('resize', follow);
		return () => window.removeEventListener('resize', follow);
	}, []);
	//	a floor, because a window shorter than the two bands would ask for a
	//	negative height and react-data-grid draws nothing then
	const room = Math.max(240, viewport - navbarHeight - statusHeight);

	const [open, setOpen] = useState(false);
	const version = versionOf(viewerBuild, api.revision);

	return (
		<div>
			<Rail
				tabs={tabs}
				chosen={chosen}
				onPick={onPick}
				width={railWidth}
				bottom={statusHeight}
				headHeight={navbarHeight}
				head={<BuildMark />} />

			{filters && (
				<Offcanvas show={open} onHide={() => setOpen(false)} placement="end" scroll={true}>
					<Offcanvas.Header>
						<Offcanvas.Title>Filter</Offcanvas.Title>
						<Button size="sm" variant="light" title="close" onClick={() => setOpen(false)}><BsXLg /></Button>
					</Offcanvas.Header>
					<Offcanvas.Body>{filters}</Offcanvas.Body>
				</Offcanvas>
			)}

			<div style={{ marginLeft: railWidth }}>
				<Navbar bg="light" expand="md" ref={navbarRef} style={{ paddingLeft: '0.5rem', paddingRight: '0.5rem' }}>
					<Navbar.Text className="me-auto">{(tabs.find((tab) => tab.mode === chosen) || {}).label || ''}</Navbar.Text>
					{tools}
					{filters && (
						<Button size="sm" variant="light" title="filter" onClick={() => setOpen(true)}><BsMenuButton /></Button>
					)}
				</Navbar>
				<TableRoom.Provider value={room}>{children}</TableRoom.Provider>
			</div>

			{/*	room for the band, so the end of a table is not behind it */}
			<div style={{ height: statusHeight }} />
			<StatusBar
				ref={statusRef}
				build={<BuildMark
					label={version}
					entries={[
						{ name: 'version', value: version },
						{ name: 'built', value: api.built },
					]} />}
				items={band} />
		</div>
	);
}
