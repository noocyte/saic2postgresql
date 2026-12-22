# Changelog

## [0.3.1](https://github.com/noocyte/saic2postgresql/compare/v0.3.0...v0.3.1) (2026-12-22)


### Bug Fixes

* don't report a parked, silent car as unhealthy ([#11](https://github.com/noocyte/saic2postgresql/issues/11)) ([4b35dd7](https://github.com/noocyte/saic2postgresql/commit/4b35dd76a76b672e235a162416465e2fda8e9e9b))

## [0.3.0](https://github.com/noocyte/saic2postgresql/compare/v0.2.0...v0.3.0) (2026-12-22)


### Features

* support MQTT username/password ([#9](https://github.com/noocyte/saic2postgresql/issues/9)) ([d7dc933](https://github.com/noocyte/saic2postgresql/commit/d7dc9337a85f803e223a70241eea9a18c7d19bd1)), closes [#8](https://github.com/noocyte/saic2postgresql/issues/8)

## [0.2.0](https://github.com/noocyte/saic2postgresql/compare/v0.1.5...v0.2.0) (2026-12-05)


### Features

* /metrics with the time of the last MQTT message ([#6](https://github.com/noocyte/saic2postgresql/issues/6)) ([9b1a504](https://github.com/noocyte/saic2postgresql/commit/9b1a5047dd4e2a7b164a673ee6a0af9846b47a09))

## [0.1.5](https://github.com/noocyte/saic2postgresql/compare/v0.1.4...v0.1.5) (2026-12-05)


### Bug Fixes

* don't store a position before location, odometer and SoC have arrived ([#4](https://github.com/noocyte/saic2postgresql/issues/4)) ([ff75d10](https://github.com/noocyte/saic2postgresql/commit/ff75d10bd3287151ef89d693d23f6a1b90ef0d5c))

## [0.1.4](https://github.com/noocyte/saic2postgresql/compare/v0.1.3...v0.1.4) (2026-11-13)


### Bug Fixes

* break route lines between separate drives on map ([68fe9a7](https://github.com/noocyte/saic2postgresql/commit/68fe9a776d5e670aa22bc5c783801ee8a87ead06))
* review cleanups for OSRM matching, charge recovery and health checks ([93bb9e1](https://github.com/noocyte/saic2postgresql/commit/93bb9e1bb8705ed08ef6272dd570ee76278d0571))
* review cleanups for OSRM matching, charge recovery and health checks ([f0df494](https://github.com/noocyte/saic2postgresql/commit/f0df4949793a3cb5f230fe76380d3baf8beb0934))
