# ardanlabs-test

## Packaging mechanic

- Folder not for contents, but for purposeful API.
- All packages are `1st class` - basic unit of compilation. Don't have concept of `sub-folder` despite of a source tree.
- 2 packages can't cross import.
- Open parts of the package to other package with capitalize vs decaptialize
- `internal` folder is special name for hiding (can't `import`) package to external packages outside parent's `internal` folder.

## Design Philosophy

- **To be purposeful, packages must provide, not contain**
  - Packages must be named with the intent to describe what it provides.
  - Packages must not become a dumping ground of disparate concerns.
- **To be usable, packages must designed with the user as their focus**
  - Packages must be intuitive and simple to use.
  - Packages must respect their impact on resources and performance.
  - Packages must protect user's application from cascading changes.
  - Packages must prevent the need for type assertions to the concrete.
  - Packages must reduce, minimize and simplify its code base.
- **To be portable, packages must be designed with reusability in mind**
  - Packages must aspire for the highest level of portability.
  - Packages must reduce setting policy when it's reasonable and pratical.
  - Packages must not become a single point of dependency.
