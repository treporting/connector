//	a message as it goes between viewer-connector and reporter-connector -
//	Encrypted of rest-api-connector.json
//
//	AES-256-GCM with a key derived from the passphrase by PBKDF2 with
//	HMAC-SHA256, a salt and an iv of its own per message, each base64. The
//	browser's own Web Crypto API does it, so no library of the viewer has to;
//	reporter-connector reads and writes the same with the standard library
//	of Go (model.Seal, model.Open).

const iterations = 600000;
const saltSize = 16;
const ivSize = 12;

function toBase64(bytes) {
	let text = "";
	for (const b of new Uint8Array(bytes)) {
		text += String.fromCharCode(b);
	}
	return btoa(text);
}

function fromBase64(text) {
	return Uint8Array.from(atob(text), (c) => c.charCodeAt(0));
}

//	the AES-GCM key the passphrase and the salt make
async function keyOf(passphrase, salt) {
	const material = await crypto.subtle.importKey(
		"raw", new TextEncoder().encode(passphrase), "PBKDF2", false, ["deriveKey"]);
	return crypto.subtle.deriveKey(
		{ name: "PBKDF2", hash: "SHA-256", salt, iterations },
		material, { name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]);
}

//	the text encrypted with the passphrase, as the json of Encrypted
//
// @implements SR_9@1.2.1, SR_12@1.2.1, SR_14@1.1.1
export async function seal(text, passphrase) {
	const salt = crypto.getRandomValues(new Uint8Array(saltSize));
	const iv = crypto.getRandomValues(new Uint8Array(ivSize));
	const key = await keyOf(passphrase, salt);
	const ciphertext = await crypto.subtle.encrypt({ name: "AES-GCM", iv }, key, new TextEncoder().encode(text));
	return JSON.stringify({ salt: toBase64(salt), iv: toBase64(iv), ciphertext: toBase64(ciphertext) });
}

//	the text of the json of Encrypted, decrypted with the passphrase; throws
//	where it is no such message or the passphrase is another
//
// @implements SR_10@1.2.1
export async function open(body, passphrase) {
	const sealed = JSON.parse(body);
	const key = await keyOf(passphrase, fromBase64(sealed.salt));
	const plain = await crypto.subtle.decrypt(
		{ name: "AES-GCM", iv: fromBase64(sealed.iv) }, key, fromBase64(sealed.ciphertext));
	return new TextDecoder().decode(plain);
}
