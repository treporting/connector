//	copied from viewer-trace, which is the template for the frame of every viewer
//
//	the build, as one identification of what is running: this viewer's counter,
//	then the revision the api reports of itself
//
//	The counter is the build's stamp, "unknown" where the build stamped none -
//	a plain `npm run dev` - and then it is shown as "unknown" and not as
//	"vunknown": the v says a number follows (SR_42), which it did until
//	2026-12-11.
export function versionOf(build, apiRevision) {
	const viewer = !build || build === "unknown" ? "unknown" : "v" + build;
	return apiRevision ? viewer + "." + apiRevision : viewer;
}
