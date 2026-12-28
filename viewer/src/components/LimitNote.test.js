import { describe, it, expect, afterEach } from "vitest";
import { render, cleanup } from "@testing-library/react";
import LimitNote from "./LimitNote";

//	revisions shown up to a limit say so, with the limit; fewer are all
//
// @implements TC_24@1.1.1, TC_25@1.1.1
describe("LimitNote", () => {

	afterEach(cleanup);

	it("says of a list as long as the limit that it ends there, with the limit", () => {
		const { container } = render(<LimitNote count={30} limit={30} what="commits" holder="branch" />);
		expect(container.textContent).toBe("the newest 30 commits - the branch may hold more");
	});

	it("says nothing of a list shorter than the limit", () => {
		const { container } = render(<LimitNote count={29} limit={30} what="commits" holder="branch" />);
		expect(container.textContent).toBe("");
	});
});
