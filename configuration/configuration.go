// Package configuration is what the operator gathers for one project and
// gives to every run of an import: which repository holds which project, the
// levels each of them holds, and which libraries each release delivers.
//
// The repositories are the customer's and say none of it - no levels.yaml is
// read, no release is told from a tag's name. One file per rproject, yaml,
// with a head per repository:
//
//	organization: treporting
//	rproject:
//	  name: process & tools
//	  repositories:
//	    - name: specs-and-deploy-process
//	      head:
//	        - {key: r1, name: PROC, prefix: PROC, level: rules}
//	        - {key: r2, name: TOOL, prefix: TOOL}
//	lproject:
//	  - name: tools
//	    repository: tools
//	    head:
//	      - {key: r5, name: SR, prefix: SR}
//	releases:
//	  T046:
//	    tools: [T046.0, T046.1]
//	storage: sqlite:/data/process-and-tools.db
//
// storage is where every run writes, gel where it is left out, or the
// running reporter it hands everything to, reporter:<url> - see StorageMode.
//
// Each run reads one repository, and of it the levels of its head alone: an
// old tag of a repository holds what has moved elsewhere since - the SRs of
// tools stood in specs-and-deploy-process until T045. The head of the project
// is the heads of the repositories one after another, the rproject's first.
//
// A repository of the rproject is read by release, an lproject by library,
// and releases says which release a library is delivered into. A release may deliver several libraries, of
// one subsystem and of several. The order of releases and of each list is
// the order in time: the library before T046.1 of tools is T046.0.
package configuration

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Configuration is one project as the operator gathered it
type Configuration struct {
	Organization string     `yaml:"organization"`
	RProject     RProject   `yaml:"rproject"`
	LProjects    []LProject `yaml:"lproject"`
	Releases     Releases   `yaml:"releases"`

	// the priorities and the safety classes of the project, each in order
	// from the lowest to the highest - the order a value is carried down by
	// where the parents differ, and the one the reporter answers them in.
	// Left out, the defaults stand: low, medium, high and EMPTY, QM, A, B,
	// C, D - see the extractor's rankings.
	Priorities []string `yaml:"priorities"`
	Safety     []string `yaml:"safety"`

	// the storage a run writes into: gel where
	// left out, or sqlite:<file>, the file the operator then brings to the
	// reporter. gel's instance and its password are not here but in the file
	// of -fo, which the configuration of a project is no place for. Or
	// reporter:<url>, a running reporter that keeps it in its storage
	// e.g. reporter:http://localhost:8086.
	Storage string `yaml:"storage"`

	// the head of the project: the heads of the repositories one after
	// another, the rproject's first - not written, put together by Parse
	Head []Column `yaml:"-"`
}

// RProject is the vehicle project and the repositories it is in
type RProject struct {
	Name         string       `yaml:"name"`
	Repositories []Repository `yaml:"repositories"`
}

// Repository is a repository of the rproject, the system that holds it and
// its address there, and the levels it holds
//
//	System and URL as the schema of the configuration names them: GITHUB,
//	SVN, JFROG, FILE, BITBUCKET, CONFLUENCE or JIRA, and e.g.
//	https://api.github.com/repos/<owner>/<repo>. extractor-trace asks the
//	connector of that system.
type Repository struct {
	Name   string   `yaml:"name"`
	System string   `yaml:"system"`
	URL    string   `yaml:"url"`
	Head   []Column `yaml:"head"`
}

// Systems are the values of system the schema of the configuration knows.
//
// @implements SR_1@1.2.1
var Systems = []string{"GITHUB", "SVN", "JFROG", "FILE", "BITBUCKET", "CONFLUENCE", "JIRA"}

// LProject is a subsystem of the rproject, the repository it is in, and the
// levels that holds
//
//	Path is the folder of the repository the subsystem is in, where a
//	repository holds several - trace holds reporter, viewer, mcp, storage and
//	extractor, each with requirements of its own. A run of such a
//	repository names the subsystem and reads the files below its folder
//	only. Left out, the subsystem is the whole repository, which then holds
//	no other.
//
//	Files are files of the repository outside that folder that its runs read
//	too, each by its path from the root: the object code report at the root
//	of trace, testreports/object-code.md, holds the functions of every
//	subsystem.
type LProject struct {
	Name       string   `yaml:"name"`
	Repository string   `yaml:"repository"`
	System     string   `yaml:"system"`
	URL        string   `yaml:"url"`
	Path       string   `yaml:"path"`
	Files      []string `yaml:"files"`
	Head       []Column `yaml:"head"`
}

// Column is a column of the head: the key the reporter knows the level by,
// the name it is shown with, the prefixes of the keys of its objects, the
// views it stands in, the level the files say where it is another - rules
// for r1 - the paths of its files and, on d1, the categories of its files
//
//	Views is a comma-separated list - sys, swe, risk - as the viewer offers
//	them. Left out, the column stands where its key puts it (keyColumns of
//	the storage).
//
//	Prefix is one prefix or several: a level may hold objects of several, r3
//	the requirements of the architecture ARC and its rationale and decisions
//	ARCR and ARCD. Every object whose key begins with one of them stands in
//	the column.
//
//	VerificationMethod false says the requirements of this column are not
//	verified, so none of them misses a test: PROC, the rules, are approved by
//	their merge (formats.md of specs-and-deploy-process). Left out, it is
//	true. Said here and not read off an empty verification_method of the
//	data: the converter takes what the files say and interprets nothing.
//
//	Paths are the files of the level, each a pattern of the path from the
//	folder of the lproject, as configuration.schema.json gives its form:
//	testcases/software.yaml, *_test.go. Left out, the level holds no files;
//	named, at least one, none empty and none twice.
//
//	Categories are named on d1: the category of a file on d1 whose own type
//	names none, by the paths of its files, in the form of Paths, as
//	configuration.schema.json gives it: Verificationresult for
//	verifications/*.jpg. Left out, there are none; named, at least one, each
//	with a category and at least one path.
type Column struct {
	Key    string   `yaml:"key"`
	Name   string   `yaml:"name"`
	Prefix Prefixes `yaml:"prefix"`
	Views  string   `yaml:"views"`
	Level  string   `yaml:"level"`
	Paths  []string `yaml:"paths"`

	Categories         []Category `yaml:"categories"`
	VerificationMethod *bool      `yaml:"verification_method"`
}

// Category is a category of the files on d1 and the paths of its files, each
// a pattern as a path of a column is.
type Category struct {
	Category string   `yaml:"category"`
	Paths    []string `yaml:"paths"`
}

// Prefixes are the prefixes of the keys of the objects of a column, written
// as one - prefix: ARC - or as a list - prefix: [ARC, ARCR, ARCD].
type Prefixes []string

// UnmarshalYAML reads the prefixes as one or as a list; an empty one is none.
//
// @implements SR_1@1.2.1
func (p *Prefixes) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		*p = nil
		if node.Value != "" {
			*p = Prefixes{node.Value}
		}
		return nil
	case yaml.SequenceNode:
		var list []string
		if err := node.Decode(&list); err != nil {
			return err
		}
		*p = list
		return nil
	default:
		return fmt.Errorf("line %d: prefix is one prefix or a list of them", node.Line)
	}
}

// Has says whether prefix is one of the prefixes.
func (p Prefixes) Has(prefix string) bool {
	return prefix != "" && slices.Contains(p, prefix)
}

// String is the prefixes as a list writes them, comma-separated: ARC,ARCR,ARCD.
func (p Prefixes) String() string {
	return strings.Join(p, ",")
}

// Verified says whether the requirements of this column are verified: true
// unless the configuration says verification_method: false.
func (c Column) Verified() bool {

	return c.VerificationMethod == nil || *c.VerificationMethod
}

// Releases is the releases in the order of the file
type Releases []Release

// Release is a release and the libraries it delivers
type Release struct {
	Name      string
	Libraries []Library
}

// Library is a tag of a subsystem
type Library struct {
	Subsystem string
	Tag       string
}

// UnmarshalYAML reads releases as the mapping it is written as, keeping its
// order, which a map would lose
func (r *Releases) UnmarshalYAML(node *yaml.Node) error {

	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: releases is a mapping of release to subsystem to tags", node.Line)
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		release := Release{Name: node.Content[i].Value}
		delivers := node.Content[i+1]
		if delivers.Kind == yaml.ScalarNode && delivers.Tag == "!!null" {
			*r = append(*r, release) // a release that delivers no library
			continue
		}
		if delivers.Kind != yaml.MappingNode {
			return fmt.Errorf("line %d: release %s is a mapping of subsystem to tags", delivers.Line, release.Name)
		}
		for j := 0; j+1 < len(delivers.Content); j += 2 {
			subsystem := delivers.Content[j].Value
			var tags []string
			if err := delivers.Content[j+1].Decode(&tags); err != nil {
				return fmt.Errorf("line %d: the tags of %s in %s: %w", delivers.Content[j+1].Line, subsystem, release.Name, err)
			}
			for _, tag := range tags {
				release.Libraries = append(release.Libraries, Library{Subsystem: subsystem, Tag: tag})
			}
		}
		*r = append(*r, release)
	}
	return nil
}

// Read reads the configuration of a file, and gives its content too, for a
// program that is handed it rather than the path
//
// @implements SR_1@1.2.1
func Read(path string) (*Configuration, []byte, error) {

	content, err := os.ReadFile(path) //nolint:gosec // G304: the file of the configuration the operator names
	if err != nil {
		return nil, nil, err
	}
	c, err := Parse(content)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, content, nil
}

// Parse reads a configuration, and refuses one that leaves open what a run
// needs to know
//
// @implements SR_1@1.2.1
func Parse(content []byte) (*Configuration, error) {

	var c Configuration
	if err := yaml.Unmarshal(content, &c); err != nil {
		return nil, err
	}

	var problems []string
	if c.Organization == "" {
		problems = append(problems, "no organization")
	}
	if c.RProject.Name == "" {
		problems = append(problems, "no rproject")
	}
	if len(c.RProject.Repositories) == 0 {
		problems = append(problems, "no repository of the rproject")
	}
	repositories := map[string]bool{}
	for _, each := range c.RProject.Repositories {
		if each.Name == "" || repositories[each.Name] {
			problems = append(problems, fmt.Sprintf("repository %q named twice or not at all", each.Name))
		}
		if len(each.Head) == 0 {
			problems = append(problems, fmt.Sprintf("repository %q without a head", each.Name))
		}
		if each.System != "" && !slices.Contains(Systems, each.System) {
			problems = append(problems, fmt.Sprintf("repository %q: system %q, not one of %s",
				each.Name, each.System, strings.Join(Systems, ", ")))
		}
		repositories[each.Name] = true
	}
	subsystems := map[string]bool{}
	inRepository := map[string][]LProject{}
	for _, each := range c.LProjects {
		if each.Name == "" || each.Repository == "" || repositories[each.Repository] || subsystems[each.Name] {
			problems = append(problems, fmt.Sprintf("lproject %q without a repository of its own", each.Name))
		}
		if len(each.Head) == 0 {
			problems = append(problems, fmt.Sprintf("lproject %q without a head", each.Name))
		}
		if each.Files != nil && len(each.Files) == 0 {
			problems = append(problems, fmt.Sprintf("lproject %q names files and none", each.Name))
		}
		named := map[string]bool{}
		for _, file := range each.Files {
			if file == "" || named[file] {
				problems = append(problems, fmt.Sprintf("lproject %q: file %q empty or named twice", each.Name, file))
			}
			named[file] = true
		}
		if each.System != "" && !slices.Contains(Systems, each.System) {
			problems = append(problems, fmt.Sprintf("lproject %q: system %q, not one of %s",
				each.Name, each.System, strings.Join(Systems, ", ")))
		}
		for _, other := range inRepository[each.Repository] {
			if other.System != each.System || other.URL != each.URL {
				problems = append(problems, fmt.Sprintf("lprojects %q and %q are in the repository %q and name another system or url",
					other.Name, each.Name, each.Repository))
			}
		}
		subsystems[each.Name] = true
		inRepository[each.Repository] = append(inRepository[each.Repository], each)
	}
	for _, each := range c.LProjects {
		repositories[each.Repository] = true
	}
	//	a repository of several subsystems: each in a folder of its own
	for repository, held := range inRepository {
		if len(held) < 2 {
			continue
		}
		paths := map[string]bool{}
		for _, each := range held {
			if each.Path == "" || paths[each.Path] {
				problems = append(problems, fmt.Sprintf("lproject %q shares the repository %s without a path of its own",
					each.Name, repository))
			}
			paths[each.Path] = true
		}
	}

	//	a column a later head names again, the same in every field, is the
	//	one the head already has: subsystems in one project hold the same
	//	levels - the SR of every folder of trace is r5. Within one head, or
	//	said otherwise, it is a second column of one key.
	var heads [][]Column
	for _, each := range c.RProject.Repositories {
		heads = append(heads, each.Head)
	}
	for _, each := range c.LProjects {
		heads = append(heads, each.Head)
	}
	keys := map[string]Column{}
	for _, own := range heads {
		inThisHead := map[string]bool{}
		for _, column := range own {
			before, named := keys[column.Key]
			if column.Key == "" || inThisHead[column.Key] || (named && !sameColumn(before, column)) {
				problems = append(problems, fmt.Sprintf("head column %q named twice or without a key", column.Key))
			}
			if column.Paths != nil && len(column.Paths) == 0 {
				problems = append(problems, fmt.Sprintf("head column %q names paths and none", column.Key))
			}
			seen := map[string]bool{}
			for _, path := range column.Paths {
				if path == "" || seen[path] {
					problems = append(problems, fmt.Sprintf("head column %q: path %q empty or named twice", column.Key, path))
				}
				seen[path] = true
			}
			if column.Categories != nil && len(column.Categories) == 0 {
				problems = append(problems, fmt.Sprintf("head column %q names categories and none", column.Key))
			}
			for _, category := range column.Categories {
				if category.Category == "" || len(category.Paths) == 0 {
					problems = append(problems, fmt.Sprintf("head column %q: category %q without a name or without paths", column.Key, category.Category))
				}
			}
			inThisHead[column.Key] = true
			if !named {
				keys[column.Key] = column
				c.Head = append(c.Head, column)
			}
		}
	}
	delivered := map[Library]string{}
	releases := map[string]bool{}
	for _, release := range c.Releases {
		if releases[release.Name] {
			problems = append(problems, "release "+release.Name+" twice")
		}
		releases[release.Name] = true
		for _, library := range release.Libraries {
			if !subsystems[library.Subsystem] {
				problems = append(problems, fmt.Sprintf("release %s delivers %s@%s, which is no lproject",
					release.Name, library.Subsystem, library.Tag))
			}
			if before, twice := delivered[library]; twice {
				problems = append(problems, fmt.Sprintf("%s@%s delivered into %s and into %s",
					library.Subsystem, library.Tag, before, release.Name))
			}
			delivered[library] = release.Name
		}
	}
	if _, _, err := c.StorageMode(); err != nil {
		problems = append(problems, err.Error())
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("configuration: %s", strings.Join(problems, "; "))
	}
	return &c, nil
}

// StorageMode is the mode of the storage the configuration names, and where
// it is: gel and nothing, sqlite and its file, or reporter and its address.
//
//	Named the way the reporter's /version names a store. mysql: and pg: are
//	refused until a run writes them, as generateTestData refuses them.
func (c *Configuration) StorageMode() (mode, place string, err error) {

	if c.Storage == "" || c.Storage == "gel" {
		return "gel", "", nil
	}
	mode, place, _ = strings.Cut(c.Storage, ":")
	switch mode {
	case "sqlite":
		if place == "" {
			return "", "", fmt.Errorf("storage %q names no file: sqlite:<file>", c.Storage)
		}
	case "reporter":
		if !strings.HasPrefix(place, "http://") && !strings.HasPrefix(place, "https://") {
			return "", "", fmt.Errorf("storage %q names no address: reporter:http://<host>:<port>", c.Storage)
		}
	default:
		return "", "", fmt.Errorf("storage %q: gel, sqlite:<file> or reporter:<url>", c.Storage)
	}
	return mode, place, nil
}

// sameColumn says whether two columns say the same in every field
func sameColumn(a, b Column) bool {

	return a.Key == b.Key && a.Name == b.Name && slices.Equal(a.Prefix, b.Prefix) && a.Level == b.Level &&
		slices.Equal(a.Paths, b.Paths) && slices.EqualFunc(a.Categories, b.Categories, sameCategory) &&
		a.Verified() == b.Verified()
}

// sameCategory says whether two categories of a column are named alike: the
// same name and the same paths, in their order.
func sameCategory(a, b Category) bool {

	return a.Category == b.Category && slices.Equal(a.Paths, b.Paths)
}

// ProjectOf is the project a run of a repository reads, and whether it is a
// subsystem
//
//	lproject names the subsystem where the repository holds several, and is
//	empty otherwise; a repository of several read without it is no project.
func (c *Configuration) ProjectOf(repository, lproject string) (project string, subsystem bool, ok bool) {

	for _, each := range c.RProject.Repositories {
		if each.Name == repository {
			return c.RProject.Name, false, lproject == ""
		}
	}
	held := c.SubsystemsIn(repository)
	for _, each := range held {
		if each.Name == lproject || (lproject == "" && len(held) == 1) {
			return each.Name, true, true
		}
	}
	return "", false, false
}

// SystemOf is the system that holds a repository and its address there, as
// the configuration names them: empty where it names none.
func (c *Configuration) SystemOf(repository string) (system, url string) {

	for _, each := range c.RProject.Repositories {
		if each.Name == repository {
			return each.System, each.URL
		}
	}
	for _, each := range c.LProjects {
		if each.Repository == repository {
			return each.System, each.URL
		}
	}
	return "", ""
}

// SubsystemsIn is the subsystems a repository holds, in the order of the file
func (c *Configuration) SubsystemsIn(repository string) []LProject {

	var held []LProject
	for _, each := range c.LProjects {
		if each.Repository == repository {
			held = append(held, each)
		}
	}
	return held
}

// PathOf is the folder of the repository a subsystem is in: empty for the
// whole repository, and for the rproject
func (c *Configuration) PathOf(project string) string {

	for _, each := range c.LProjects {
		if each.Name == project {
			return each.Path
		}
	}
	return ""
}

// FilesOf is the files of the repository outside its folder a subsystem's
// runs read too, by their paths from the root: none for the rproject and
// for a subsystem that names none
//
// @implements SR_1@1.2.1
func (c *Configuration) FilesOf(project string) []string {

	for _, each := range c.LProjects {
		if each.Name == project {
			return each.Files
		}
	}
	return nil
}

// HeadOf is the levels a project holds in a repository: what a run of it
// reads
func (c *Configuration) HeadOf(repository, project string) []Column {

	for _, each := range c.RProject.Repositories {
		if each.Name == repository {
			return each.Head
		}
	}
	for _, each := range c.LProjects {
		if each.Repository == repository && each.Name == project {
			return each.Head
		}
	}
	return nil
}

// SubsystemNames is the lprojects, in the order of the file
func (c *Configuration) SubsystemNames() []string {

	var names []string
	for _, each := range c.LProjects {
		names = append(names, each.Name)
	}
	return names
}

// ReleaseOf is the release a library of a subsystem is delivered into
func (c *Configuration) ReleaseOf(subsystem, tag string) (string, bool) {

	for _, release := range c.Releases {
		if slices.Contains(release.Libraries, Library{subsystem, tag}) {
			return release.Name, true
		}
	}
	return "", false
}

// LibraryBefore is the library of a subsystem delivered before this one, in
// the order of the file: the one its code is compared with
func (c *Configuration) LibraryBefore(subsystem, tag string) (before string, release string, ok bool) {

	for _, each := range c.Releases {
		for _, library := range each.Libraries {
			if library.Subsystem != subsystem {
				continue
			}
			if library.Tag == tag {
				return before, release, before != ""
			}
			before, release = library.Tag, each.Name
		}
	}
	return "", "", false
}

// ReleaseBefore is the release before this one, in the order of the file
func (c *Configuration) ReleaseBefore(name string) (string, bool) {

	for i, each := range c.Releases {
		if each.Name == name {
			if i == 0 {
				return "", false
			}
			return c.Releases[i-1].Name, true
		}
	}
	return "", false
}

// LevelOfPrefix is the key of the column whose objects' keys begin with
// prefix, one of its prefixes: TOOL for r2, ARCR for r3
//
// @implements SR_1@1.2.1
func (c *Configuration) LevelOfPrefix(prefix string) (string, bool) {

	for _, column := range c.Head {
		if column.Prefix.Has(prefix) {
			return column.Key, true
		}
	}
	return "", false
}

// ColumnOf is the column a level of the files is shown in: its own, or the
// one whose level it is - r1 for rules
func (c *Configuration) ColumnOf(level string) string {

	for _, column := range c.Head {
		if column.Level != "" && column.Level == level {
			return column.Key
		}
	}
	return level
}
