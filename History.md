# 2.5.6 / 2026-12-31

> [!WARNING]
> This release fixes GHSA-932x-8g7v-79gr which caused the HIBP check to always report passwords as not breached. Updating the CLI, server, or library is advised, especially when using the CLI's `--check-hibp` flag or the library's `CheckHIBPPasswordHash` function.

  * fix: comparison against HIBP password API had wrong comparison
  * fix: detect pattern at end of password
  * chore(deps): update alpine docker tag to v3.25.1 (#397)
  * chore(deps): update dependency eslint-plugin-vue to v10.14.0 (#401)
  * chore(deps): update dependency globals to v17.15.1 (#403)
  * chore(deps): update typescript-eslint monorepo to v8.77.0 (#402)
  * fix(deps): update dependency vue-i18n to v11.7.1 (#406)
  * fix(deps): update dependency vue to v3.5.48 (#399)

# 2.5.5 / 2026-12-18

  * chore(deps): update alpine docker tag to v3.25.0 (#383)
  * chore(deps): update dependency eslint-plugin-vue to v10.13.0 (#378)
  * chore(deps): update dependency eslint to v10.17.0 (#392)
  * chore(deps): update dependency globals to v17.15.0 (#380)
  * chore(deps): update dependency vue-eslint-parser to v10.5.1 (#379)
  * chore(deps): update ghcr.io/luzifer-docker/pnpm docker tag to v11.29.1 (#390)
  * chore(deps): update golang docker tag to v1.27.5 (#387)
  * chore(deps): update typescript-eslint monorepo to v8.76.0 (#394)
  * chore(sec): update transitive dependencies
  * fix(deps): update dependency bootstrap to v5.3.9 (#366)
  * fix(deps): update dependency vue-i18n to v11.5.1 (#395)
  * fix(deps): update dependency vue to v3.5.47 (#382)
  * fix(deps): update module github.com/luzifer/go_helpers/http to v0.12.12 (#355)
  * fix(deps): update module golang.org/x/crypto to v0.62.0 (#396)
  * fix(deps): update module golang.org/x/text to v0.45.0 (#389)

# 2.5.4 / 2026-10-25

  * chore(sec): update transitive nodejs dependencies
  * chore(deps): update github.com/Luzifer/password/lib/v2 to v2.4.5
  * fix(deps): update dependency vue-i18n to v11.4.16 (#342)
  * fix(deps): update dependency vue to v3.5.44 (#339)
  * fix(deps): update module github.com/luzifer/go_helpers/http to v0.12.10 (#317)
  * fix(deps): update module github.com/sirupsen/logrus to v1.10.2 (#303)
  * fix(deps): update module golang.org/x/crypto to v0.58.0 (#335)
  * fix(deps): update module golang.org/x/text to v0.43.0 (#334)

# 2.5.3 / 2026-08-26

  * chore(sec): update transitive node dependencies
  * fix(deps): update dependency @fortawesome/fontawesome-free to v7.3.1 (#260)
  * fix(deps): update dependency vue-i18n to v11.4.9 (#298)
  * fix(deps): update dependency vue to v3.5.41 (#281)
  * fix(deps): update module github.com/luzifer/go_helpers/http to v0.12.5 (#196)
  * fix(deps): update module github.com/sirupsen/logrus to v1.10.1 (#295)
  * fix(deps): update module github.com/stretchr/testify to v1.12.1 (#294)
  * fix(deps): update module golang.org/x/crypto to v0.55.0 (#287)
  * fix(deps): update module golang.org/x/text to v0.41.0 (#288)

# 2.5.2 / 2026-02-20

  * fix(deps): update dependency vue-i18n to v11.2.8
  * fix(deps): update dependency vue to v3.5.28
  * fix(deps): update module github.com/sirupsen/logrus to v1.9.4
  * fix(deps): update module golang.org/x/crypto to v0.48.0
  * fix(deps): update module golang.org/x/text to v0.34.0
  * chore: replace go\_helpers/v2 monolith; fix false-positives

# 2.5.1 / 2025-12-17

  * fix(deps): update dependency bootstrap to v5.3.8
  * fix(deps): update dependency vue-i18n to v11.2.2
  * fix(deps): update dependency vue to v3.5.25
  * fix(deps): update module github.com/spf13/cobra to v1.10.2
  * fix(deps): update module github.com/stretchr/testify to v1.11.1
  * fix(deps): update module golang.org/x/crypto to v0.46.0
  * fix(deps): update module golang.org/x/text to v0.32.0

# 2.5.0 / 2025-07-13

  * feat: update dependencies, port to Bootstrap 5 and Vue 3
  * feat: make lib an independent module
  * feat: add localization for interface
  * feat: add docker publishing to GHCR

# 2.4.2 / 2024-12-12

  * Update Go dependencies

# 2.4.1 / 2024-12-12

  * Update node dependencies
  * Update Go dependencies

# 2.4.0 / 2024-04-07

  * CI: Replace build-system
  * Modernize code, replace broken library
  * Update dependencies

# 2.3.0 / 2022-06-28

  * SEC: fix usage of insecure RNG
  * Move JS build to esbuild / resolve vulnerabilities
  * Build javascript directly in container
  * Switch from bindata to go:embed
  * Update dependencies

# 2.2.0 / 2019-12-01

  * [#6] Add support for xkcd separator to CLI / WebUI

# 2.1.0 / 2019-12-01

  * [#6] Add optional separator to XKCD passwords

# 2.0.5 / 2019-07-14

  * Fix: Adjust to new build script

# 2.0.4 / 2019-07-14

  * Fix node package vulnerabilities, switch to NPM

# 2.0.3 / 2019-02-28

  * Fix missing variables for Github publishing

# 2.0.2 / 2019-02-28

  * Fix import paths and update depdencies

# 2.0.1 / 2019-02-28

  * Fix: Broken versioned import path

# 2.0.0 / 2019-02-28

  - Fix broken vendoring for library users (closes #4)
    - **Breaking:** Move command to `cmd/password` subdir
  - **Breaking:** Drop support for Alfred workflow
  - Add support for Go 1.11+ modules

# 1.13.1 / 2019-02-01

  * Fix: Add missing dependencies

# 1.13.0 / 2019-01-31

  * Add ability to check the passwords against HIBP database

# 1.12.1 / 2019-01-01

  * Update README
  * Build on more Go versions

# 1.12.0 / 2019-01-01

  * Port application to Bootstrap 4
  * Fix: Copy&Paste error

# 1.11.1 / 2018-12-30

  * Fix: Load JS earlier

# 1.11.0 / 2018-12-30

  * Port from coffeescript to plain ES6
  * Ensure fonts are loaded from local instead of gfonts
  * Enable gzip compression on assets
  * Fix: RawGit is closing down, use Github URL
  * Update vendored libraries

# 1.10.3 / 2018-12-30

  * Fix: Mime guessing takes only the extension

# 1.10.2 / 2018-12-30

  * Update Dockerfile
  * Fix: Serve needs to provide proper mime types

# 1.10.1 / 2018-03-21

  * Fix: Workflow building broken by zipping artifacts
  * Beautify History.md
  * Add hint for XKCD style passwords

# 1.10.0 / 2018-03-21

  * Make generated passwords actionable again (#3 - Thanks to @funkjedi)
  * Update workflow library

# 1.9.0 / 2017-10-31

  * Add commandline flag to generate multiple passwords

# 1.8.0 / 2017-10-31

  * Add XKCD style password generator in library
  * Add ability to generate XKCD style passwords to tool
  * Add ability for XKCD style passwords to workflow

# 1.7.1 / 2017-10-06

  * Fix: Vendor new dependencies

# 1.7.0 / 2017-10-06

  * Add option to workflow to copy hashed versions
  * Implement JSON output with password hashes

# 1.6.2 / 2017-09-22

  * Fix location of workflow in the frontend
  * Add instructions for Alfred workflow
  * Move workflow building to extra script

# 1.6.1 / 2017-09-22

  * Fix: Need to download submodules before packaging

# 1.6.0 / 2017-09-22

  * Rebuilt workflow for better design and auto-update

# 1.5.0 / 2017-09-22

  * Include workflow building into build process
  * Fix: Travis build broken through different tools

# 1.4.0 / 2017-09-22

  * Add buttons to README
  * Replace Apache license stub with proper license
  * Remove references to GoBuilder
  * Add Github release publishing
  * Remove static versioning
  * Vendor dependencies
  * Update Dockerfile to golang:alpine template
  * Fix: Dockerfile had wrong argument usage

# 1.3.0 / 2015-05-29

  * Replaced codegangsta/cli by spf13/cobra
  * Fixed some wording / URLs in README

# 1.2.2 / 2015-05-10

  * Fix: Blacklisted characters were not excluded from passwords

# 1.2.1 / 2015-05-10

  * Added links to extension & documentation
  * Fix: Load bootstrap theme via HTTPs

# 1.2.0 / 2015-05-10

  * Included web frontend into server

# 1.1.0 / 2015-05-03

  * Added test for password generation
  * Moved error handling for short passwords to library

# 1.0.2 / 2015-05-03

  * Fix: Ensured minimal length of passwords
  * Switched to https protocol
  * Added additional insecure password test
  * Added API documentation to README

# 1.0.1 / 2015-05-02

  * Dockerized for API deployment
  * Added travis build and README

# 1.0.0 / 2015-05-02

  * Initial running version
