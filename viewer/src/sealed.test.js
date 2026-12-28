import { describe, it, expect } from "vitest";
import { seal, open } from "./sealed";

//	a message sealed with the passphrase is opened with it and not with
//	another, and what reporter-connector sealed - model.Seal, written once in
//	Go - is opened here
//
// @implements TC_18@1.1.1, TC_19@1.1.1, TC_20@1.1.1
describe("sealed", () => {

	it("opens what it sealed with the same passphrase", async () => {
		const sealed = await seal("the systems", "passphrase of the test");
		expect(Object.keys(JSON.parse(sealed))).toEqual(["salt", "iv", "ciphertext"]);
		expect(await open(sealed, "passphrase of the test")).toBe("the systems");
	});

	it("does not open it with another passphrase", async () => {
		const sealed = await seal("the systems", "passphrase of the test");
		await expect(open(sealed, "another")).rejects.toThrow();
	});

	it("opens what reporter-connector sealed", async () => {
		const reporter = '{"salt":"tYg1kGeGCZGk6jSUQSAkkw==","iv":"CtXYs9owsvpIwFum","ciphertext":"vr/Vrv/yyyeZnnMzN6XqvS96Q7V+NjMhwkdb0gKhjmWVmf+ORkux/9g5mFyK2KrBqxqv"}';
		expect(await open(reporter, "passphrase of the test")).toBe('[{"system":"GITHUB","name":"code"}]');
	});
});
