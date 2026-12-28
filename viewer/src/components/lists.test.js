import { describe, it, expect, afterEach, beforeAll, afterAll, vi } from "vitest";
import { render, cleanup } from "@testing-library/react";

import TableGithubOrganizations from "./TableGithubOrganizations";
import TableBitbucketProjects from "./TableBitbucketProjects";
import TableConfluenceSpaces from "./TableConfluenceSpaces";
import TableJiraProjects from "./TableJiraProjects";
import TableGithubRepositories from "./TableGithubRepositories";
import TableBitbucketRepositories from "./TableBitbucketRepositories";
import TableJfrogRepositories from "./TableJfrogRepositories";
import TableGithubBranches from "./TableGithubBranches";
import TableGithubTags from "./TableGithubTags";
import TableBitbucketBranches from "./TableBitbucketBranches";
import TableBitbucketTags from "./TableBitbucketTags";
import TableJiraVersions from "./TableJiraVersions";
import TableGithubFiles from "./TableGithubFiles";
import TableSvnEntries from "./TableSvnEntries";
import TableJfrogItems from "./TableJfrogItems";
import TableConfluencePages from "./TableConfluencePages";
import TableSvnRevisions from "./TableSvnRevisions";
import TableBitbucketCommits from "./TableBitbucketCommits";
import TableBitbucketChanges from "./TableBitbucketChanges";

//	the lists a source system answers, each in its table: what the table
//	shows of one row, the heads of its columns and the text of its cells

//	the heads of the columns and the cells of the first row of the grid
function shown(container) {
	const rows = [...container.querySelectorAll('[role="row"]')];
	const cells = (row) => [...row.querySelectorAll('[role="columnheader"], [role="gridcell"]')]
		.map((cell) => cell.textContent);
	return { heads: rows.length > 0 ? cells(rows[0]) : [], first: rows.length > 1 ? cells(rows[1]) : [] };
}

//	the table drawn with the one row, and what it shows of it
function showing(Table, row) {
	const { container } = render(<Table initialRows={[row]} />);
	return shown(container);
}

//	the cell under the head named, in the first row
function cell(seen, head) {
	return seen.first[seen.heads.indexOf(head)];
}

//	a grid as wide and high as a window: jsdom measures every element 0 by 0
//	and has no ResizeObserver, so the grid would be 1 pixel wide and draw the
//	first columns only
let measured;
beforeAll(() => {
	vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} });
	measured = vi.spyOn(Element.prototype, "getBoundingClientRect")
		.mockReturnValue({ width: 4000, height: 800, top: 0, left: 0, right: 4000, bottom: 800, x: 0, y: 0 });
});
afterAll(() => {
	measured.mockRestore();
	vi.unstubAllGlobals();
});

afterEach(cleanup);

// @implements TC_1@1.1.1, TC_2@1.1.1, TC_3@1.1.1, TC_4@1.1.1
describe("the organizations of the source system chosen", () => {

	it("of GITHUB: the organizations, with their login", () => {
		const seen = showing(TableGithubOrganizations, { id: 7, login: "treporting" });
		expect(cell(seen, "login")).toBe("treporting");
	});

	it("of BITBUCKET: the projects, with their key and name", () => {
		const seen = showing(TableBitbucketProjects, { key: "TR", name: "trace", type: "NORMAL" });
		expect([cell(seen, "key"), cell(seen, "name")]).toEqual(["TR", "trace"]);
	});

	it("of CONFLUENCE: the spaces, with their key and name", () => {
		const seen = showing(TableConfluenceSpaces, { key: "DOC", name: "documentation", type: "global" });
		expect([cell(seen, "key"), cell(seen, "name")]).toEqual(["DOC", "documentation"]);
	});

	it("of JIRA: the projects, with their key and name", () => {
		const seen = showing(TableJiraProjects, { key: "TR", name: "trace", id: "1001" });
		expect([cell(seen, "key"), cell(seen, "name")]).toEqual(["TR", "trace"]);
	});
});

// @implements TC_5@1.1.1, TC_6@1.1.1, TC_7@1.1.1
describe("the repositories of an organization chosen", () => {

	it("of GITHUB: the repositories, with their name", () => {
		const seen = showing(TableGithubRepositories, { id: 1, name: "connector", description: "", visibility: "public",
			owner: { login: "treporting" } });
		expect(cell(seen, "name")).toBe("connector");
	});

	it("of BITBUCKET: the repositories, with their slug and name", () => {
		const seen = showing(TableBitbucketRepositories, { slug: "connector", name: "Connector", scmId: "git", public: true });
		expect([cell(seen, "slug"), cell(seen, "name")]).toEqual(["connector", "Connector"]);
	});

	it("of JFROG: the repositories, with their key", () => {
		const seen = showing(TableJfrogRepositories, { key: "libs-release", description: "", type: "LOCAL",
			packageType: "Generic" });
		expect(cell(seen, "key")).toBe("libs-release");
	});
});

// @implements TC_8@1.1.1, TC_9@1.1.1, TC_10@1.1.1
describe("the branches and the tags of a repository chosen", () => {

	it("of GITHUB: a branch and a tag, with their name", () => {
		expect(cell(showing(TableGithubBranches, { name: "main", commit: { sha: "a1" } }), "name")).toBe("main");
		expect(cell(showing(TableGithubTags, { name: "P0521.0", commit: { sha: "b2" } }), "name")).toBe("P0521.0");
	});

	it("of BITBUCKET: a branch and a tag, with their name", () => {
		const branch = showing(TableBitbucketBranches, { id: "refs/heads/main", displayId: "main", latestCommit: "a1",
			isDefault: true });
		const tag = showing(TableBitbucketTags, { id: "refs/tags/P0521.0", displayId: "P0521.0", latestCommit: "b2" });
		expect(branch.first).toContain("main");
		expect(tag.first).toContain("P0521.0");
	});

	it("of JIRA: the versions, with their name", () => {
		const seen = showing(TableJiraVersions, { name: "1.2.0", releaseDate: "2026-12-01", released: true,
			archived: false, id: "10" });
		expect(cell(seen, "name")).toBe("1.2.0");
	});
});

// @implements TC_11@1.1.1, TC_12@1.1.1, TC_13@1.1.1, TC_14@1.1.1
describe("the files of a branch or tag chosen, each with its path in the repository", () => {

	it("of GITHUB: a file with its path", () => {
		const seen = showing(TableGithubFiles, { sha: "c3", path: "viewer/src/urls.js", mode: "100644", type: "blob" });
		expect(seen.first.join(" ")).toContain("viewer/src/urls.js");
	});

	it("of SVN: an entry with its path", () => {
		const seen = showing(TableSvnEntries, { path: "trunk/README", type: "file", size: 12, revisionID: 5,
			createdAt: "2026-12-01", createdFrom: "dev" });
		expect(cell(seen, "path")).toBe("trunk/README");
	});

	it("of JFROG: an item with its path", () => {
		const seen = showing(TableJfrogItems, { path: "motor/1.2.3/motor.zip", folder: false,
			lastModified: "2026-12-01", modifiedBy: "dev" });
		expect(cell(seen, "path")).toBe("motor/1.2.3/motor.zip");
	});

	it("of CONFLUENCE: a page with its path", () => {
		const seen = showing(TableConfluencePages, { path: "Home/Release notes", id: "42", version: 3,
			when: "2026-12-01", author: "dev" });
		expect(cell(seen, "path")).toBe("Home/Release notes");
	});
});

// @implements TC_15@1.1.1, TC_16@1.1.1
describe("the revisions with their author, their date and the files they changed", () => {

	it("of SVN: a revision with its author, its date and the files it changed", () => {
		const seen = showing(TableSvnRevisions, { id: 5, createdAt: "2026-12-01T10:00:00Z", createdFrom: "dev",
			comment: "fix", added: [{ path: "/trunk/a.go" }], modified: [{ path: "/trunk/b.go" }] });
		expect([cell(seen, "createdFrom"), cell(seen, "createdAt"), cell(seen, "changed")])
			.toEqual(["dev", "2026-12-01T10:00:00Z", "A /trunk/a.go, M /trunk/b.go"]);
	});

	it("of BITBUCKET: a commit with its author and its date, and the files it changed", () => {
		const commit = showing(TableBitbucketCommits, { id: "a1b2", displayId: "a1b2", author: "dev",
			date: "2026-12-01T10:00:00.000Z", message: "fix" });
		expect([cell(commit, "author"), cell(commit, "date")]).toEqual(["dev", "2026-12-01T10:00:00.000Z"]);
		cleanup();
		const changes = showing(TableBitbucketChanges, { path: "src/a.go", type: "MODIFY" });
		expect(cell(changes, "path")).toBe("src/a.go");
	});
});
