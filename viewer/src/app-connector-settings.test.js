import { describe, it, expect, afterEach, beforeAll, afterAll, beforeEach, vi } from "vitest";
import { render, cleanup, fireEvent, waitFor, screen } from "@testing-library/react";
import { seal, open } from "./sealed";

//	the page of the source systems as a whole, against a reporter that is
//	not there: each request it sends is recorded, and answered as
//	reporter-connector answers it

//	the page renders itself into #root when it is loaded; the one here is
//	set aside, and each test renders a page of its own
document.body.innerHTML = '<div id="root"></div>';
const { default: App } = await import("./app-connector-settings");
document.getElementById("root").remove();

const key = "passphrase of the test";

//	a grid as wide and high as a window: jsdom measures every element 0 by 0
//	and has no ResizeObserver, so the grid would be 1 pixel wide; and it
//	scrolls a cell chosen into view, which jsdom cannot
let measured;
beforeAll(() => {
	Element.prototype.scrollIntoView = () => {};
	vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} });
	measured = vi.spyOn(Element.prototype, "getBoundingClientRect")
		.mockReturnValue({ width: 4000, height: 800, top: 0, left: 0, right: 4000, bottom: 800, x: 0, y: 0 });
});
afterAll(() => {
	measured.mockRestore();
	delete Element.prototype.scrollIntoView;
	vi.unstubAllGlobals();
});

//	the requests sent, in their order: the method, the path with its query,
//	and the body
let sent;
//	what the reporter answers to the check of a system
let reached;

beforeEach(() => {
	sent = [];
	reached = { status: "ok" };
});

afterEach(cleanup);

//	a reporter holding the systems given
function reporter(systems) {
	vi.stubGlobal("fetch", async (url, settings = {}) => {
		const method = settings.method || "GET";
		const at = new URL(url);
		sent.push({ method, path: at.pathname + at.search, body: settings.body });
		const json = (value) => ({ ok: true, json: async () => value, text: async () => JSON.stringify(value) });
		if (method === "GET" && at.pathname === "/api/v1/systems") {
			const sealed = await seal(JSON.stringify(systems), key);
			return { ok: true, text: async () => sealed, json: async () => JSON.parse(sealed) };
		}
		if (method === "POST" && at.pathname === "/api/v1/connect") {
			return json(reached);
		}
		if (method === "PUT") {
			return json({ status: "new system added" });
		}
		if (method === "PATCH") {
			return json({ status: "system changed" });
		}
		return json({});
	});
}

//	the page opened with the key, on the tab named
async function opened(systems, tab) {
	reporter(systems);
	render(<App />);
	fireEvent.change(document.getElementById("passphrase"), { target: { value: key } });
	fireEvent.click(screen.getByRole("button", { name: "open" }));
	fireEvent.click(await screen.findByTitle(tab));
}

//	the field of the id given set to the value
function enter(id, value) {
	fireEvent.change(document.getElementById(id), { target: { value } });
}

//	the requests of the method given
function of(method) {
	return sent.filter((each) => each.method === method);
}

//	what a request sealed, opened
async function unsealed(request) {
	return JSON.parse(await open(request.body, key));
}

const github = { id: 3, system: "GITHUB", urlBase: "https://api.github.com", urlRoot: "", username: "dev",
	email: "dev@example.com", project: "trace", name: "code", keys: "" };

// @implements TC_17@1.1.1
describe("add a source system with its kind, its address and its access entered", () => {

	it("sends the system with all that was entered, sealed, to be added", async () => {
		await opened([], "new/change");
		enter("formSystem", "GITHUB");
		enter("formUrlBase", "https://api.github.com");
		enter("formUrlRoot", "/api/v3");
		fireEvent.click(screen.getAllByRole("button", { name: "next" })[0]);
		enter("formEmail", "dev@example.com");
		enter("formName", "dev");
		enter("formPassword", "secret");
		fireEvent.click(screen.getAllByRole("button", { name: "next" })[1]);
		fireEvent.click(await screen.findByRole("button", { name: "next" }));
		enter("formProject", "trace");
		enter("formSystemName", "code");
		enter("formKeys", "TR");
		fireEvent.click(screen.getByRole("button", { name: "add" }));

		await waitFor(() => expect(of("PUT")).toHaveLength(1));
		expect(of("PUT")[0].path).toBe("/api/v1/systems");
		expect(await unsealed(of("PUT")[0])).toEqual({ system: "GITHUB", urlBase: "https://api.github.com",
			urlRoot: "/api/v3", email: "dev@example.com", username: "dev", password: "secret", project: "trace",
			name: "code", keys: "TR" });
		expect(await screen.findByText(/new system added/)).toBeTruthy();
	});
});

// @implements TC_22@1.1.1, TC_23@1.1.1
describe("show whether a source system can be reached with the address and access entered, before it is added", () => {

	//	the system entered, up to its check
	async function checked() {
		await opened([], "new/change");
		enter("formSystem", "SVN");
		enter("formUrlBase", "https://svn.apache.org/repos/asf/");
		fireEvent.click(screen.getAllByRole("button", { name: "next" })[0]);
		enter("formName", "dev");
		enter("formPassword", "secret");
		fireEvent.click(screen.getAllByRole("button", { name: "next" })[1]);
		await waitFor(() => expect(of("POST")).toHaveLength(1));
	}

	it("checks the address and the access entered, and shows that the system answered", async () => {
		await checked();
		const check = of("POST")[0];
		expect(check.path).toBe("/api/v1/connect");
		expect(await unsealed(check)).toMatchObject({ system: "SVN", urlBase: "https://svn.apache.org/repos/asf/",
			username: "dev", password: "secret" });
		expect(await screen.findByText(/"status": "ok"/)).toBeTruthy();
		expect(screen.getByRole("button", { name: "next" })).toBeTruthy();
		expect(of("PUT")).toHaveLength(0);
	});

	it("shows why a system that does not answer cannot be reached, and adds nothing", async () => {
		reached = { status: "not reached", reason: "401 Unauthorized" };
		await checked();
		expect(await screen.findByText(/401 Unauthorized/)).toBeTruthy();
		expect(screen.queryByRole("button", { name: "next" })).toBeNull();
		expect(screen.getByRole("button", { name: "done" }).disabled).toBe(true);
		expect(of("PUT")).toHaveLength(0);
	});
});

//	the menu of the row of the system shown, and its item named chosen
async function chosen(item) {
	const cell = await screen.findByText(github.urlBase);
	fireEvent.contextMenu(cell);
	fireEvent.click(await screen.findByText(item));
}

// @implements TC_21@1.1.1
describe("remove a source system chosen", () => {

	it("asks the reporter to remove the system chosen, and reads the list anew", async () => {
		await opened([github], "systems");
		const reads = () => of("GET").filter((each) => each.path === "/api/v1/systems").length;
		await waitFor(() => expect(reads()).toBe(2));
		await chosen("delete");
		await waitFor(() => expect(of("DELETE")).toHaveLength(1));
		expect(of("DELETE")[0].path).toBe("/api/v1/systems?systemId=3");
		await waitFor(() => expect(reads()).toBe(3));
	});
});

// @implements TC_26@1.1.1, TC_27@1.1.1
describe("change a source system chosen, with what was entered when it was added but its kind", () => {

	it("shows what it was added with, its kind fixed and no password, and sends the change to the system", async () => {
		await opened([github], "systems");
		await chosen("change");

		expect(await screen.findByText(/change system 3: step 1 of 4/)).toBeTruthy();
		expect(document.getElementById("formSystem").disabled).toBe(true);
		expect(document.getElementById("formUrlBase").value).toBe("https://api.github.com");
		enter("formUrlBase", "https://github.example.com");
		fireEvent.click(screen.getAllByRole("button", { name: "next" })[0]);
		expect(document.getElementById("formName").value).toBe("dev");
		expect(document.getElementById("formPassword").value).toBe("");
		fireEvent.click(screen.getAllByRole("button", { name: "next" })[1]);

		await waitFor(() => expect(of("POST")).toHaveLength(1));
		expect(of("POST")[0].path).toBe("/api/v1/connect?systemId=3");
		fireEvent.click(await screen.findByRole("button", { name: "next" }));
		expect(document.getElementById("formProject").value).toBe("trace");
		expect(document.getElementById("formSystemName").value).toBe("code");
		fireEvent.click(screen.getByRole("button", { name: "add" }));

		await waitFor(() => expect(of("PATCH")).toHaveLength(1));
		expect(of("PATCH")[0].path).toBe("/api/v1/systems?systemId=3");
		expect(await unsealed(of("PATCH")[0])).toEqual({ system: "GITHUB", urlBase: "https://github.example.com",
			urlRoot: "", email: "dev@example.com", username: "dev", password: "", project: "trace", name: "code",
			keys: "" });
		expect(of("PUT")).toHaveLength(0);
	});

	it("says the password left empty keeps the one the system has", async () => {
		await opened([github], "systems");
		await chosen("change");
		fireEvent.click(screen.getAllByRole("button", { name: "next" })[0]);
		expect(screen.getByText(/Leave it empty to keep the password the system has/)).toBeTruthy();
	});
});
