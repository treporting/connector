# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P053.1
- Commit: e60ec75
- Date: 2026-12-28

## Go

| Function | Called by tests | Statements |
|---|---|---|
| configuration/configuration.go@Column.Verified | yes | 1/1 |
| configuration/configuration.go@Configuration.ColumnOf | yes | 4/4 |
| configuration/configuration.go@Configuration.FilesOf | yes | 4/4 |
| configuration/configuration.go@Configuration.HeadOf | yes | 6/7 |
| configuration/configuration.go@Configuration.LevelOfPrefix | yes | 4/4 |
| configuration/configuration.go@Configuration.LibraryBefore | yes | 6/8 |
| configuration/configuration.go@Configuration.PathOf | yes | 3/4 |
| configuration/configuration.go@Configuration.ProjectOf | yes | 8/8 |
| configuration/configuration.go@Configuration.ReleaseBefore | yes | 4/6 |
| configuration/configuration.go@Configuration.ReleaseOf | yes | 4/4 |
| configuration/configuration.go@Configuration.StorageMode | yes | 2/10 |
| configuration/configuration.go@Configuration.SubsystemNames | no | 0/4 |
| configuration/configuration.go@Configuration.SubsystemsIn | yes | 5/5 |
| configuration/configuration.go@Configuration.SystemOf | no | 0/7 |
| configuration/configuration.go@Parse | yes | 74/83 |
| configuration/configuration.go@Prefixes.Has | yes | 1/1 |
| configuration/configuration.go@Prefixes.String | yes | 1/1 |
| configuration/configuration.go@Prefixes.UnmarshalYAML | yes | 10/11 |
| configuration/configuration.go@Read | no | 0/7 |
| configuration/configuration.go@Releases.UnmarshalYAML | yes | 14/19 |
| configuration/configuration.go@sameColumn | yes | 1/1 |
| Total | 18/21 | 152/199 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
