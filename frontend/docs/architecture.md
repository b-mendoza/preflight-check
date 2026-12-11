# Current frontend architecture

## Testing and tooling

[package.json](../package.json) owns commands and toolchain pins. The [lint plugin reference](../eslint-plugin-preflight-check/README.md) records custom rules and static-check limits.

ESLint and the Oxlint generator both read `eslint-config/policy.ts`. The generator migrates native rules. It removes the IDs in `eslint-config/eslint-only-rules.json`. It adds a native JSX file-extension check with an exemption for routes. It atomically replaces `.oxlintrc.json`. The ESLint bridge reads that file. The bridge disables the ESLint copies of the native rules and their aliases. The ownership tests check the files that ESLint selects.

The parity tool replays comparable upstream ESLint test cases under their original options for native Oxlint rules. It skips cases when the ESLint verdict changes under `latest` or type-aware replay cannot check the edition. It skips case options that JSON cannot keep. It skips cases when Oxlint does not select a fixture extension, or when a plain-JavaScript source mode changes the ESLint verdict. It also runs four focused `jsx-a11y/anchor-has-content` cases with the enabled frontend options. It counts findings only when case options match the frontend configuration. The CLI prints counted misses, counted false positives, pinned-count drops, stale accepted-difference entries, and the count of comparable rules with zero matching-option coverage. The tool enforces pinned upstream capture counts for every plugin and aborts on hard Oxlint runner errors. The parity workflow runs separately from normal lint because it downloads the pinned test suites.

The custom rule fixtures run with type information in the Vitest `tooling` project. `lint:eslint` and `fix:eslint` use the metadata cache. CI restores the cache, but each checkout gives new file times, so CI lints every file again. A content cache would reuse results for unchanged files after a type change in a dependency. `lint:colocated-test` runs `require-colocated-test` without the cache on `src/**/*.test.{ts,tsx}` in each `pnpm lint`. The rule reads other files, but the cache checks only the linted file and its configuration.

Vitest runs tooling and server tests in Node. Client tests run in happy-dom.

The CI workflow runs only lint and Vitest.
