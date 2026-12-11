# spine-go

[![Go Reference](https://pkg.go.dev/badge/github.com/evcc-io/spine-go.svg)](https://pkg.go.dev/github.com/evcc-io/spine-go)

> [!NOTE]
> This is the [evcc-io](https://github.com/evcc-io) fork of [enbility/spine-go](https://github.com/enbility/spine-go). It is meant as a permanent replacement for the enbility library and is maintained by evcc-io for quicker development, bug fixes and more features. Use `go get github.com/evcc-io/spine-go` to add it to your project.
>
> Many thanks to [enbility](https://github.com/enbility) for creating the original library.

## Changes compared to enbility/spine-go

- Partial updates of setpoint constraints, needed by the room temperature configuration use cases of [eebus-go](https://github.com/evcc-io/eebus-go)
- Subscription and binding requests received before detailed discovery are deferred instead of rejected (port of enbility/spine-go#107)
- Unchanged features are kept on repeated detailed discovery (port of enbility/spine-go#113)
- Use case, binding and subscription data updates are serialized
- The remote device remove event is published only once
- Write approval counts of other pending writes are kept
- `NumberType` accepts scientific notation

## Introduction

This library provides an implementation of SPINE 1.3 in [go](https://golang.org), which is part of the [EEBUS](https://eebus.org) specification.

Basic understanding of the EEBUS concepts SHIP and SPINE to use this library is required. Please check the corresponding specifications on the [EEBUS downloads website](https://www.eebus.org/media-downloads/).

This repository was started as part of the [eebus-go](https://github.com/evcc-io/eebus-go) before it was moved into its own repository and this separate go package.

__Important:__ In contrast to the EEBUS recommendation to use a "Generic" client feature, this library does not support this for the local device! Instead one should create a feature type with the client role for every required feature.

## Documentation

### Technical Analysis

The `analysis-docs/` directory contains comprehensive technical analysis of the SPINE-go implementation:

- **[Start Here](analysis-docs/README_START_HERE.md)** - Navigation guide for different audiences
- **[Executive Summary](analysis-docs/EXECUTIVE_SUMMARY.md)** - High-level overview for business stakeholders
- **Detailed Analysis** - In-depth technical documentation covering:
  - SPINE specification analysis and critical issues
  - Implementation quality assessment
  - Specification deviations and undefined behaviors
  - Improvement roadmap with prioritized recommendations
- **Specific Issues** - Focused analysis of key implementation topics:
  - Binding and orchestration patterns
  - Version management architecture
  - Identifier validation and update semantics

This documentation provides essential insights for production deployments, multi-vendor compatibility considerations, and understanding the safety features built into spine-go.

## Packages

### api

This package contains required interfaces. They are used extensivly to be able to mock everything and implement tests that focus specificaly on a limited set of interface implementations

### integrationtests

This packge contains tests that cover implementations of multiple packages in concert.

### mocks

This package contains auto generated mocks for the interfaces defined in the api package using [Mockery](https://github.com/vektra/mockery).

### model

This package contains the go represenation of the SPINE data model. It makes use of go tags for proper JSON serialization and also for implementing generic SPINE feature to function and data mapping.

### spine

This package contains the implementation for working with the SPINE devices, entites, features, functions and data.

### util

This package contains generic helpers used by most of the packages, e.g. for working with pointers.
