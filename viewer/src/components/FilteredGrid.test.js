import { describe, it, expect, afterEach } from "vitest";
import { render, fireEvent, cleanup } from "@testing-library/react";
import FilteredGrid, { matchesFilters, textOf } from "./FilteredGrid";

//	the filter box in the head of each column, as every table here has it

const columns = [
	//	with widths, as every table gives them: one without has the grid
	//	measure it, by CSS.escape, which jsdom does not have
	{ key: "name", name: "name", width: 200 },
	{ key: "commit", name: "commit", width: 300, renderCell: (props) => JSON.stringify(props.row.commit) },
];
const rows = [
	{ name: "main", commit: { sha: "a1" } },
	{ name: "1-feature", commit: { sha: "b2" } },
	{ name: "2-Feature", commit: { sha: "c3" } },
];

//	the names of the rows the grid draws
function namesOf(container) {
	return [...container.querySelectorAll('[role="row"]')].slice(1)
		.map((row) => row.querySelector('[role="gridcell"]').textContent);
}

describe("FilteredGrid", () => {

	afterEach(cleanup);

	it("draws a filter box in the head of each column", () => {
		const { getByLabelText } = render(<FilteredGrid columns={columns} rows={rows} rowKeyGetter={(r) => r.name} />);
		expect(getByLabelText("filter name")).toBeTruthy();
		expect(getByLabelText("filter commit")).toBeTruthy();
	});

	it("keeps the rows whose column holds the text, ignoring case", () => {
		const { container, getByLabelText } = render(<FilteredGrid columns={columns} rows={rows} rowKeyGetter={(r) => r.name} />);
		expect(namesOf(container)).toEqual(["main", "1-feature", "2-Feature"]);
		fireEvent.change(getByLabelText("filter name"), { target: { value: "feature" } });
		expect(namesOf(container)).toEqual(["1-feature", "2-Feature"]);
	});

	it("reads an object in a column as its json", () => {
		expect(textOf({ sha: "b2" })).toBe('{"sha":"b2"}');
		expect(textOf(null)).toBe("");
		expect(rows.filter((r) => matchesFilters(r, { commit: "B2" })).map((r) => r.name)).toEqual(["1-feature"]);
	});

	it("passes every row while the filters are empty or blank", () => {
		expect(rows.filter((r) => matchesFilters(r, { name: "  ", commit: "" }))).toHaveLength(3);
	});
});
