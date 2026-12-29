# Changelog

## [1.1.0](https://github.com/drumandbytes/momentarr/compare/v1.0.2...v1.1.0) (2026-12-29)


### Features

* log the age of reused and rejected clearances ([b81d97e](https://github.com/drumandbytes/momentarr/commit/b81d97e6944098fcd1c9e606302fe74643f15471))


### Bug Fixes

* skip the cache for requests with a proxy or session ([7b0435d](https://github.com/drumandbytes/momentarr/commit/7b0435d756d3f6d426addef0b03b8d94a0750949))

## [1.0.2](https://github.com/drumandbytes/momentarr/compare/v1.0.1...v1.0.2) (2026-09-27)


### Bug Fixes

* make /tmp writable so the image runs without a /tmp mount ([#7](https://github.com/drumandbytes/momentarr/issues/7)) ([5d0a576](https://github.com/drumandbytes/momentarr/commit/5d0a57640ace1cb510d2a5bea96e50449d1cfd0d))

## [1.0.1](https://github.com/drumandbytes/momentarr/compare/v1.0.0...v1.0.1) (2026-09-27)


### Bug Fixes

* cross-compile natively instead of building arm64 under QEMU ([#3](https://github.com/drumandbytes/momentarr/issues/3)) ([3aa5b3a](https://github.com/drumandbytes/momentarr/commit/3aa5b3a55b42d70f50250eacced283a7c2a86548))
* probe the backend without triggering a solve, keep clearances up to 30 days ([#4](https://github.com/drumandbytes/momentarr/issues/4)) ([9dd03a7](https://github.com/drumandbytes/momentarr/commit/9dd03a7aa9db993c2dc7666d4b91f6464c9c8578))

## 1.0.0 (2026-09-27)


### Features

* caching, serialising proxy for FlareSolverr-compatible solvers ([#1](https://github.com/drumandbytes/momentarr/issues/1)) ([06e4de5](https://github.com/drumandbytes/momentarr/commit/06e4de5a2fe6deb8e73ef18972f784ee1cd1f36f))
