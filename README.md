# ardanlabs-test

## Packaging mechanic

- Folder not for contents, but for purposeful API.
- All packages are `1st class` - basic unit of compilation. Don't have concept of `sub-folder` despite of a source tree.
- 2 packages can't cross import.
- Open parts of the package to other package with capitalize vs decaptialize
- `internal` folder is special name for hiding (can't `import`) package to external packages outside parent's `internal` folder.
