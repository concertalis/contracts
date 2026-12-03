# Glossary

## Qualified ID

A stable identifier made of a namespace and a name joined by a slash, such as `app/user.service`, so two components comparing the same value always get the same ordering.

## Schema version

A major, minor and patch value that names the version of a shared wire shape, rendered as `major.minor.patch` and compared rather than parsed as free text.

## Source span

The file and one-based start and end region a graph node came from, which is a region of source rather than the single point a diagnostic names.

## Revision

An opaque marker attached to a node or diagnostic so a consumer can tell one observation of the same symbol from another.

## Severity

The tri-state weight of a diagnostic — info, warning or error — which decides whether a batch of diagnostics is allowed to stop a build.

## Diagnostic

The shared shape of a problem report: schema version, code, severity, symbol, location, related entries, suggestions and revision.

## Capability

A single thing a component declares it can do, carrying a qualified ID, a description and the path the capability applies to.

## Manifest

A component's declaration of its name, schema version and capabilities, read by the composition root and by `intelligence` instead of being guessed at runtime.

## Code registry

The set of diagnostic codes the ecosystem has agreed on, which rejects a duplicate code at registration so one code can never mean two things.
