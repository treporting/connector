//go:build unit

package configuration

import (
	"slices"
	"strings"
	"testing"
)

const processAndTools = `
organization: treporting
rproject:
  name: process & tools
  repositories:
    - name: specs-and-deploy-process
      head:
        - {key: r1, name: PROC, prefix: PROC, level: rules}
        - {key: r2, name: TOOL, prefix: TOOL}
lproject:
  - name: tools
    repository: tools
    head:
      - {key: r5, name: SR, prefix: SR}
  - name: other
    repository: other-repo
    head:
      - {key: r6, name: SA}
releases:
  T045:
    tools: [T045.0]
  T046:
    tools: [T046.0, T046.1]
    other: [2.3]
`

// the repositories say which project they hold, a release delivers several
// libraries, and the order of the file is the order in time
func Test_Parse_AReleaseDeliversSeveralLibraries(t *testing.T) {

	c, err := Parse([]byte(processAndTools))
	if err != nil {
		t.Fatal(err)
	}
	if project, subsystem, ok := c.ProjectOf("specs-and-deploy-process", ""); !ok || subsystem || project != "process & tools" {
		t.Errorf("specs-and-deploy-process holds %q, subsystem %v", project, subsystem)
	}
	if project, subsystem, ok := c.ProjectOf("tools", ""); !ok || !subsystem || project != "tools" {
		t.Errorf("tools holds %q, subsystem %v", project, subsystem)
	}
	if _, _, ok := c.ProjectOf("unknown", ""); ok {
		t.Errorf("a repository not configured holds a project")
	}

	for _, tt := range []struct{ subsystem, tag, release string }{
		{"tools", "T046.0", "T046"}, {"tools", "T046.1", "T046"}, {"other", "2.3", "T046"}, {"tools", "T045.0", "T045"},
	} {
		if release, ok := c.ReleaseOf(tt.subsystem, tt.tag); !ok || release != tt.release {
			t.Errorf("%s@%s goes into %q, want %s", tt.subsystem, tt.tag, release, tt.release)
		}
	}
	if _, ok := c.ReleaseOf("tools", "T047.0"); ok {
		t.Errorf("a tag no release delivers goes into one")
	}

	if before, release, ok := c.LibraryBefore("tools", "T046.1"); !ok || before != "T046.0" || release != "T046" {
		t.Errorf("before T046.1: %q in %q", before, release)
	}
	if before, release, ok := c.LibraryBefore("tools", "T046.0"); !ok || before != "T045.0" || release != "T045" {
		t.Errorf("before T046.0: %q in %q", before, release)
	}
	if _, _, ok := c.LibraryBefore("tools", "T045.0"); ok {
		t.Errorf("the first library has one before it")
	}
	if before, ok := c.ReleaseBefore("T046"); !ok || before != "T045" {
		t.Errorf("before T046: %q", before)
	}

	//	each repository its own levels, the project's head all of them in order
	if head := c.HeadOf("tools", "tools"); len(head) != 1 || head[0].Key != "r5" {
		t.Errorf("tools holds %v", head)
	}
	if head := c.HeadOf("specs-and-deploy-process", "process & tools"); len(head) != 2 || head[1].Key != "r2" {
		t.Errorf("specs-and-deploy-process holds %v", head)
	}
	var keys []string
	for _, column := range c.Head {
		keys = append(keys, column.Key)
	}
	if strings.Join(keys, ",") != "r1,r2,r5,r6" {
		t.Errorf("the head of the project is %v, want the rproject's first", keys)
	}

	if key, ok := c.LevelOfPrefix("TOOL"); !ok || key != "r2" {
		t.Errorf("TOOL is %q", key)
	}
	if key := c.ColumnOf("rules"); key != "r1" {
		t.Errorf("rules is shown in %q", key)
	}
	if key := c.ColumnOf("r5"); key != "r5" {
		t.Errorf("r5 is shown in %q", key)
	}
}

// what a run cannot do without is refused, every problem at once
func Test_Parse_RefusesWhatLeavesARunOpen(t *testing.T) {

	_, err := Parse([]byte(`
rproject:
  name: p
  repositories:
    - name: r
lproject:
  - name: s
    repository: s-repo
    head:
      - {key: r5}
      - {key: r5}
releases:
  T1:
    tools: [1.0]
  T2:
    tools: [1.0]
`))
	if err == nil {
		t.Fatal("accepted")
	}
	for _, want := range []string{"no organization", `repository "r" without a head`, `column "r5" named twice`,
		"which is no lproject", "into T1 and into T2"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%v does not say %q", err, want)
		}
	}
}

const product = `
organization: treporting
rproject:
  name: product
  repositories:
    - name: specs-and-deploy-product
      head:
        - {key: r3, name: ARC, prefix: ARC}
        - {key: r5, name: SR, prefix: SR}
lproject:
  - name: reporter
    repository: trace
    path: reporter
    head:
      - {key: r5, name: SR, prefix: SR}
      - {key: r5tc, name: SwVal, prefix: TC}
  - name: viewer
    repository: trace
    path: viewer
    head:
      - {key: r5, name: SR, prefix: SR}
releases:
  P048:
    reporter: [P048.0]
    viewer: [P048.0]
`

// one repository holds several subsystems, each in a folder: a run names the
// subsystem, and a level two of them hold is one column of the head
func Test_Parse_SubsystemsInFoldersOfOneRepository(t *testing.T) {

	c, err := Parse([]byte(product))
	if err != nil {
		t.Fatal(err)
	}
	if project, subsystem, ok := c.ProjectOf("trace", "viewer"); !ok || !subsystem || project != "viewer" {
		t.Errorf("trace with viewer holds %q, subsystem %v, %v", project, subsystem, ok)
	}
	if _, _, ok := c.ProjectOf("trace", ""); ok {
		t.Errorf("trace read without naming a subsystem holds a project")
	}
	if _, _, ok := c.ProjectOf("trace", "mcp"); ok {
		t.Errorf("a subsystem not configured is held")
	}
	if _, _, ok := c.ProjectOf("specs-and-deploy-product", "viewer"); ok {
		t.Errorf("the repository of the rproject holds a subsystem")
	}
	if path := c.PathOf("reporter"); path != "reporter" {
		t.Errorf("reporter is in %q", path)
	}
	if head := c.HeadOf("trace", "reporter"); len(head) != 2 || head[1].Key != "r5tc" {
		t.Errorf("reporter holds %v", head)
	}
	if head := c.HeadOf("trace", "viewer"); len(head) != 1 {
		t.Errorf("viewer holds %v", head)
	}
	var keys []string
	for _, column := range c.Head {
		keys = append(keys, column.Key)
	}
	if strings.Join(keys, ",") != "r3,r5,r5tc" {
		t.Errorf("the head of the project is %v", keys)
	}
	if release, ok := c.ReleaseOf("viewer", "P048.0"); !ok || release != "P048" {
		t.Errorf("viewer@P048.0 goes into %q", release)
	}
}

// subsystems that share a repository without a folder each, and a column
// said otherwise the second time, are refused
func Test_Parse_RefusesSubsystemsWithoutAFolder(t *testing.T) {

	_, err := Parse([]byte(`
organization: treporting
rproject:
  name: product
  repositories:
    - name: specs-and-deploy-product
      head:
        - {key: r5, name: SR, prefix: SR}
lproject:
  - name: reporter
    repository: trace
    head:
      - {key: r5, name: SwRS, prefix: SR}
  - name: viewer
    repository: trace
    head:
      - {key: r5tc, name: SwVal}
`))
	if err == nil {
		t.Fatal("accepted")
	}
	for _, want := range []string{`lproject "reporter" shares the repository trace`,
		`lproject "viewer" shares the repository trace`, `column "r5" named twice`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%v does not say %q", err, want)
		}
	}
}

const architecture = `
organization: treporting
rproject:
  name: product
  repositories:
    - name: specs-and-deploy-product
      head:
        - {key: r3, name: ARC, prefix: [ARC, ARCR, ARCD]}
        - {key: r5, name: SR, prefix: SR}
        - {key: r6, name: SA}
lproject:
  - name: reporter
    repository: trace
    path: reporter
    head:
      - {key: r3, name: ARC, prefix: [ARC, ARCR, ARCD]}
releases:
  P048:
    reporter: [P048.0]
`

// a column of the head names one prefix or several: every object whose key
// begins with one of them stands in the column, a column without one holds
// none, and a column named again says the same prefixes
//
// @implements TC_1@1.1.1, TC_2@1.1.1, TC_3@1.1.1, TC_4@1.1.1
func Test_Parse_AColumnOfSeveralPrefixes(t *testing.T) {

	c, err := Parse([]byte(architecture))
	if err != nil {
		t.Fatal(err)
	}
	for prefix, want := range map[string]string{"ARC": "r3", "ARCR": "r3", "ARCD": "r3", "SR": "r5"} {
		if key, ok := c.LevelOfPrefix(prefix); !ok || key != want {
			t.Errorf("%s stands in %q, %v, want %s", prefix, key, ok, want)
		}
	}
	for _, prefix := range []string{"SA", "", "AR"} {
		if key, ok := c.LevelOfPrefix(prefix); ok {
			t.Errorf("%q stands in %s", prefix, key)
		}
	}
	if got := c.Head[0].Prefix.String(); got != "ARC,ARCR,ARCD" {
		t.Errorf("the prefixes of r3 are %q", got)
	}

	again := strings.Replace(architecture, "      - {key: r3, name: ARC, prefix: [ARC, ARCR, ARCD]}\nreleases", "      - {key: r3, name: ARC, prefix: [ARC, ARCR]}\nreleases", 1)
	if _, err := Parse([]byte(again)); err == nil {
		t.Error("r3 named again with other prefixes was taken")
	}
	mapped := strings.Replace(architecture, "prefix: SR}", "prefix: {SR: x}}", 1)
	if _, err := Parse([]byte(mapped)); err == nil {
		t.Error("a prefix that is neither one nor a list was taken")
	}
}

// an lproject names files of its repository outside its folder that its
// runs read too; the rproject and an lproject naming none have none, and
// files named but none, an empty one or one named twice are refused
//
// @implements TC_5@1.1.1, TC_6@1.1.1, TC_7@1.1.1, TC_8@1.1.1, TC_9@1.1.1, TC_10@1.1.1
func Test_Parse_TheFilesOfAnLProject(t *testing.T) {

	named := strings.Replace(architecture, "    path: reporter\n",
		"    path: reporter\n    files: [testreports/object-code.md, sbom/sbom.md]\n", 1)
	c, err := Parse([]byte(named))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.FilesOf("reporter"); !slices.Equal(got, []string{"testreports/object-code.md", "sbom/sbom.md"}) {
		t.Errorf("the files of reporter are %q", got)
	}
	if got := c.FilesOf("product"); got != nil {
		t.Errorf("the rproject has the files %q", got)
	}
	plain, err := Parse([]byte(architecture))
	if err != nil {
		t.Fatal(err)
	}
	if got := plain.FilesOf("reporter"); got != nil {
		t.Errorf("reporter names none and has %q", got)
	}

	for _, files := range []string{"[]", `[""]`, "[a.md, a.md]"} {
		wrong := strings.Replace(architecture, "    path: reporter\n", "    path: reporter\n    files: "+files+"\n", 1)
		if _, err := Parse([]byte(wrong)); err == nil {
			t.Errorf("files: %s was taken", files)
		}
	}
}

// a column of the head names the paths of its files, in their order; a
// column naming none has none, and paths named but none, an empty one or
// one named twice are refused
//
// @implements TC_13@1.1.1, TC_14@1.1.1, TC_15@1.1.1, TC_16@1.1.1, TC_17@1.1.1
func Test_Parse_ThePathsOfAColumn(t *testing.T) {

	columnOf := func(c *Configuration, key string) Column {
		for _, column := range c.Head {
			if column.Key == key {
				return column
			}
		}
		t.Fatalf("no column %s", key)
		return Column{}
	}

	named := strings.Replace(architecture, "{key: r6, name: SA}",
		"{key: r6, name: SA, paths: [testcases/software.yaml, '*_test.go']}", 1)
	c, err := Parse([]byte(named))
	if err != nil {
		t.Fatal(err)
	}
	if got := columnOf(c, "r6").Paths; !slices.Equal(got, []string{"testcases/software.yaml", "*_test.go"}) {
		t.Errorf("the paths of r6 are %q", got)
	}
	if got := columnOf(c, "r5").Paths; got != nil {
		t.Errorf("r5 names none and has %q", got)
	}

	for _, paths := range []string{"[]", `[""]`, "[a.md, a.md]"} {
		wrong := strings.Replace(architecture, "{key: r6, name: SA}", "{key: r6, name: SA, paths: "+paths+"}", 1)
		if _, err := Parse([]byte(wrong)); err == nil {
			t.Errorf("paths: %s was taken", paths)
		}
	}
}

// the column d1 of the head names categories, each with the paths of its
// files, in their order; a column naming none has none, and categories named
// but none or a category without paths are refused
//
// @implements TC_18@1.1.1, TC_19@1.1.1, TC_20@1.1.1, TC_21@1.1.1
func Test_Parse_TheCategoriesOfTheColumnD1(t *testing.T) {

	withD1 := func(d1 string) string {
		return strings.Replace(architecture, "{key: r6, name: SA}", "{key: r6, name: SA}\n        - "+d1, 1)
	}

	c, err := Parse([]byte(withD1("{key: d1, name: DOC, categories: [{category: Verificationresult, paths: ['verifications/*.jpg', 'verifications/*.md']}]}")))
	if err != nil {
		t.Fatal(err)
	}
	var d1 Column
	for _, column := range c.Head {
		if column.Key == "d1" {
			d1 = column
		}
	}
	want := []Category{{Category: "Verificationresult", Paths: []string{"verifications/*.jpg", "verifications/*.md"}}}
	if !slices.EqualFunc(d1.Categories, want, sameCategory) {
		t.Errorf("the categories of d1 are %v", d1.Categories)
	}

	c, err = Parse([]byte(withD1("{key: d1, name: DOC}")))
	if err != nil {
		t.Fatal(err)
	}
	for _, column := range c.Head {
		if column.Categories != nil {
			t.Errorf("%s names none and has %v", column.Key, column.Categories)
		}
	}

	for _, categories := range []string{"[]", "[{category: Verificationresult}]", "[{category: Verificationresult, paths: []}]"} {
		if _, err := Parse([]byte(withD1("{key: d1, name: DOC, categories: " + categories + "}"))); err == nil {
			t.Errorf("categories: %s was taken", categories)
		}
	}
}

// a repository is held by any system the schema of the configuration offers,
// and by no other
//
// @implements TC_11@1.1.1, TC_12@1.1.1
func Test_Parse_TheSystemsOfTheSchema(t *testing.T) {

	named := func(system string) string {
		return strings.Replace(product, "    - name: specs-and-deploy-product\n", "    - name: specs-and-deploy-product\n      system: "+system+"\n", 1)
	}
	for _, system := range []string{"GITHUB", "SVN", "JFROG", "FILE", "BITBUCKET", "CONFLUENCE", "JIRA"} {
		c, err := Parse([]byte(named(system)))
		if err != nil {
			t.Errorf("%s: %v", system, err)
			continue
		}
		if c.RProject.Repositories[0].System != system {
			t.Errorf("%s read as %q", system, c.RProject.Repositories[0].System)
		}
	}
	if _, err := Parse([]byte(named("DOORS"))); err == nil || !strings.Contains(err.Error(), "DOORS") {
		t.Errorf("DOORS: %v, want it refused", err)
	}
}
