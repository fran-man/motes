# Motes

The spec is in `motes-spec.md`.

## Versioning

`VERSION` holds the current version as `MAJOR.MINOR.PATCH`. It is built into
the binary, and `motes --version` prints it.

Bump it in the same commit as any functional change, meaning anything that
changes what the built binary does:

- PATCH: a bug fix.
- MINOR: a new command, flag, script operation or other addition. Breaking
  changes go here too while the major version is 0.
- MAJOR: stays at 0 for now. Don't raise it unless the owner asks.

A bump resets the numbers to its right (0.1.3 becomes 0.2.0). Changes to docs,
tests or comments, and refactors that leave behaviour alone, need no bump.

This is not the `version` field in project files, which is the file format's
version.
