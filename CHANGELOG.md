# Changelog

This file lists the changes in each release of `ocpp21types`. The version
numbers follow [Semantic Versioning](https://semver.org/). v1.0.0 is the
first release. The module path has no major-version suffix: it stays
`github.com/evcorehq/ocpp21types`.

Each release groups its changes the [Conventional
Changelog](https://github.com/conventional-changelog/conventional-changelog)
way: breaking changes first, then features, bug fixes, documentation, and build
and CI. Each line links the pull request that made the change.

Every pull request that changes the public API or a validation rule adds a
line to the `Unreleased` section, under the heading that fits. A line names the
type or function, says what changed, cites the OCPP 2.1 Edition 2 section and
links the pull request.

## [Unreleased]

### Build System and CI

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- The Release workflow checks the tag signature against the GPG keys of
  `aasanchez`, not of the repository owner. The `evcorehq` organization has
  no GPG keys, so the v1.1.0 release run failed
  ([#26](https://github.com/evcorehq/ocpp21types/pull/26)).
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit or functional) set by its name and build
  constraint. Fuzz targets and benchmarks move from `tests_fuzz/` and
  `tests_benchmark/` to beside the code, without build tags, so plain
  `go test ./...` runs every fuzz seed. The schema conformance tests become
  functional tests and read the enumeration values from the package source.
  CI runs every level under `-race`, holds each package to 90% coverage and
  checks the level of each test file. New `make` targets: `check`,
  `test-unit`, `test-functional`, `test-coverage-html`, `lint-levels`.
  `make test-all` is gone; `scripts/release.sh` runs `make check test`.
  No API change.
  ([#25](https://github.com/evcorehq/ocpp21types/pull/25))
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
  ([#28](https://github.com/evcorehq/ocpp21types/pull/28))

## [1.1.0] - 2026-12-20

This release moves the module to the `evcorehq` GitHub organization. The API
does not change.

### ⚠ Module path change

- The module path is now `github.com/evcorehq/ocpp21types`. It was
  `github.com/aasanchez/ocpp21types`. To upgrade, replace the old path with the
  new one in your imports and run `go get
  github.com/evcorehq/ocpp21types@v1.1.0`. Versions up to v1.0.0 stay available
  at the old path. ([#24](https://github.com/evcorehq/ocpp21types/pull/24))

## [1.0.0] - 2026-12-19

The first stable release. It holds the primitive datatypes, all 121
datatypes and all 110 enumerations of OCPP 2.1 Edition 2, Part 2, with the
errata sheet 2026-09, and the rules that Part 2 states for them. Tests check
every type against the official JSON schemas of Part 3, and fuzz tests
check every constructor that reads text or a number.

### Features

- `IdentifierString32`, `String200`, `String512`, `String10000`,
  `String11000`, `String17000` and `String18000`: the primitive string
  lengths that the messages of Part 2, section 1, use and the datatypes do
  not (Part 2, Generic, section 2.1.4)
  ([#19](https://github.com/evcorehq/ocpp21types/pull/19)).
- Monitoring, firmware, log, display message and battery datatypes of
  Part 2, Datatypes: `BatteryDataType` (2.8, new in 2.1),
  `ClearMonitoringResultType` (2.23), `EventDataType` (2.43, new
  `severity`), `FirmwareType` (2.48), `LogParametersType` (2.65),
  `MessageInfoType` (2.67, new `messageExtra`), `MonitoringDataType`
  (2.70), `SetMonitoringDataType` (2.88, new `periodicEventStream`),
  `SetMonitoringResultType` (2.89) and `VariableMonitoringType` (2.118,
  new `eventNotificationType`). `severity` is checked to be 0 to 9 where
  the spec says "The severity range is 0-9", and a `SetMonitoringResultType`
  has an `id` only when its `status` is `Accepted`. With this change the
  module has all 121 datatypes
  ([#15](https://github.com/evcorehq/ocpp21types/pull/15)).
- DER control datatypes of Part 2, Datatypes, all new in 2.1:
  `DERCurveGetType` (2.35), `DERCurvePointsType` (2.36), `DERCurveType`
  (2.37), `EnterServiceGetType` (2.38), `EnterServiceType` (2.39),
  `FixedPFGetType` (2.49), `FixedPFType` (2.50), `FixedVarGetType`
  (2.51), `FixedVarType` (2.52), `FreqDroopGetType` (2.53),
  `FreqDroopType` (2.54), `GradientGetType` (2.57), `GradientType` (2.58,
  errata 2026-09, item 2.27), `HysteresisType` (2.59),
  `LimitMaxDischargeGetType` (2.63), `LimitMaxDischargeType` (2.64),
  `ReactivePowerParamsType` (2.82) and `VoltageParamsType` (2.120). Ranges
  from the field text are checked: `displacement` 0 to 1, `setpoint` -100
  to 100, `gradient`, `softGradient` and `pctMaxDischargePower` 0 to 100.
  A curve that is not a default needs `startTime` and `duration`, and the
  two 10 min mean voltage fields come together
  ([#14](https://github.com/evcorehq/ocpp21types/pull/14)).
- Tariff and cost datatypes of Part 2, Datatypes, all new in 2.1:
  `ChargingPeriodType` (2.15), `ClearTariffsResultType` (2.24),
  `CostDetailsType` (2.30), `CostDimensionType` (2.31), `PriceType`
  (2.80), `TariffAssignmentType` (2.95), `TariffConditionsFixedType`
  (2.96), `TariffConditionsType` (2.97), `TariffEnergyPriceType` (2.98),
  `TariffEnergyType` (2.99), `TariffFixedPriceType` (2.100),
  `TariffFixedType` (2.101), `TariffTimePriceType` (2.102),
  `TariffTimeType` (2.103), `TariffType` (2.104), `TaxRateType` (2.105),
  `TotalCostType` (2.107), `TotalPriceType` (2.108) and `TotalUsageType`
  (2.109). The time and date fields of the tariff conditions are Go
  `string` values checked against the regex of the spec, and `PriceType`
  and `TotalPriceType` need `exclTax` or `inclTax`
  ([#13](https://github.com/evcorehq/ocpp21types/pull/13)).
- Charging profile and schedule datatypes of Part 2, Datatypes:
  `ChargingProfileType` (2.17, new `maxOfflineDuration`,
  `invalidAfterOfflineDuration`, `dynUpdateInterval`, `dynUpdateTime` and
  `priceScheduleSignature`; 1 to 3 schedules),
  `ChargingSchedulePeriodType` (2.18, new limits per phase, discharge
  limits, setpoints, `operationMode` and V2X curves),
  `ChargingScheduleType` (2.19, new `powerTolerance`, `signatureId`,
  `digestValue`, `useLocalTime`, `randomizedDelay`,
  `absolutePriceSchedule`, `priceLevelSchedule` and `limitAtSoC`),
  `ChargingScheduleUpdateType` (2.20, new in 2.1), `CompositeScheduleType`
  (2.27), `ConsumptionCostType` (2.29), `CostType` (2.32),
  `LimitAtSoCType` (2.62, new in 2.1), `RelativeTimeIntervalType` (2.83),
  `SalesTariffEntryType` (2.85), `SalesTariffType` (2.86),
  `V2XFreqWattPointType` (2.114, new in 2.1) and `V2XSignalWattPointType`
  (2.115, new in 2.1). Rules from the spec text are checked: `phaseToUse`
  1 to 3 only with `numberPhases` 1, V2X curves with at least two points,
  `v2xFreqWattCurve` and `chargingRateUnit` W for `LocalFrequency`,
  `amountMultiplier` -3 to 3, more than one schedule only for `TxProfile`, a non-zero
  `randomizedDelay` only for `TxProfile` and `TxDefaultProfile`, and
  discharge limits <= 0. The 2.0.1 "one digit fraction" rule on `limit`
  is gone in 2.1 and is not checked
  ([#12](https://github.com/evcorehq/ocpp21types/pull/12)).
- Charging needs datatypes of Part 2, Datatypes: `ACChargingParametersType`
  (2.2, decimal fields), `ChargingLimitType` (2.13, `chargingLimitSource`
  is a `String20`, new `isLocalGeneration`), `ChargingNeedsType` (2.14,
  new `availableEnergyTransfer`, `controlMode`, `mobilityNeedsMode`,
  `v2xChargingParameters`, `evEnergyOffer` and `derChargingParameters`),
  `ChargingProfileCriterionType` (2.16, `chargingLimitSource` holds 0 to 4
  `String20` items), `ClearChargingProfileType` (2.22),
  `DCChargingParametersType` (2.33, decimal fields),
  `DERChargingParametersType` (2.34, new in 2.1) and
  `V2XChargingParametersType` (2.113, new in 2.1). The decimal fields of
  the last two are checked to be zero or more, as their spec text says
  ([#11](https://github.com/evcorehq/ocpp21types/pull/11)).
- ISO 15118-20 price and power schedule datatypes of Part 2, Datatypes,
  all new in 2.1: `AbsolutePriceScheduleType` (2.1),
  `AdditionalSelectedServicesType` (2.4),
  `EVAbsolutePriceScheduleEntryType` (2.40), `EVAbsolutePriceScheduleType`
  (2.41), `EVEnergyOfferType` (2.42), `EVPowerScheduleEntryType` (2.44),
  `EVPowerScheduleType` (2.45), `EVPriceRuleType` (2.46),
  `OverstayRuleListType` (2.73), `OverstayRuleType` (2.74),
  `PriceLevelScheduleEntryType` (2.76), `PriceLevelScheduleType` (2.77),
  `PriceRuleStackType` (2.78), `PriceRuleType` (2.79),
  `RationalNumberType` (2.81) and `TaxRuleType` (2.106)
  ([#10](https://github.com/evcorehq/ocpp21types/pull/10)).
- Transaction, metering and event stream datatypes of Part 2, Datatypes:
  `ConstantStreamDataType` (2.28, new in 2.1), `MeterValueType` (2.68),
  `PeriodicEventStreamParamsType` (2.75, new in 2.1), `SampledValueType`
  (2.87), `SignedMeterValueType` (2.92, `signedMeterData` up to 32768
  characters, optional `signingMethod` and `publicKey`),
  `StreamDataElementType` (2.94, new in 2.1, errata 2026-09 item 2.29),
  `TransactionLimitType` (2.110, new in 2.1, `maxSoC` 0 to 100),
  `TransactionType` (2.111, new `operationMode`, `tariffId` and
  `transactionLimit`) and `UnitOfMeasureType` (2.112)
  ([#9](https://github.com/evcorehq/ocpp21types/pull/9)).
- Constants for `SigningMethodEnumStringType` (Part 2 - Appendices, section
  7.4), the standardized values of `signingMethod`
  ([#9](https://github.com/evcorehq/ocpp21types/pull/9)).
- Security datatypes of Part 2, Datatypes: `AuthorizationData` (2.7),
  `CertificateHashDataChainType` (2.9, at most 4
  `childCertificateHashData`), `CertificateHashDataType` (2.10),
  `CertificateStatusRequestInfoType` (2.11, new in 2.1, 1 to 5 `urls`),
  `CertificateStatusType` (2.12, new in 2.1) and `OCSPRequestDataType`
  (2.72, `responderURL` up to 2000 characters). The rule "Required when
  UpdateType is Full" is left to the message library
  ([#8](https://github.com/evcorehq/ocpp21types/pull/8)).
- Device model and provisioning datatypes of Part 2, Datatypes:
  `AddressType` (2.5, new in 2.1), `APNType` (2.6), `ChargingStationType`
  (2.21), `ComponentVariableType` (2.26), `GetVariableDataType` (2.55),
  `GetVariableResultType` (2.56, `attributeValue` when `Accepted`),
  `ModemType` (2.69), `NetworkConnectionProfileType` (2.71, optional
  `ocppVersion`, new `identity` and `basicAuthPassword`, `securityProfile`
  >= 0, no `SOAP`), `ReportDataType` (2.84, 1 to 4 `variableAttribute`),
  `SetVariableDataType` (2.90, `attributeValue` up to 2500 characters),
  `SetVariableResultType` (2.91), `VariableAttributeType` (2.116),
  `VariableCharacteristicsType` (2.117, new `maxElements` >= 1) and
  `VPNType` (2.121). `String()` hides passwords, PINs and keys
  ([#7](https://github.com/evcorehq/ocpp21types/pull/7)).
- The other 108 enumerations of Part 2, Enumerations, sections 3.1 to
  3.110, with `IsValid`, `String` and `Parse<Type>`. The values match the
  JSON schemas of Part 3. `OCPPTransportEnumType` (3.72) keeps `SOAP`, and
  `DERControlEnumType` (3.33) keeps `PowerMonitoringMustTrip` (errata
  2026-09, item 2.30) ([#5](https://github.com/evcorehq/ocpp21types/pull/5)).
- Core datatypes of Part 2, Datatypes: `AdditionalInfoType` (2.3),
  `ComponentType` (2.25), `EVSEType` (2.47, `id` > 0, `connectorId` >= 0),
  `IdTokenInfoType` (2.60, `chargingPriority` -9 to 9, each `evseId` >= 0,
  the `language2` rules), `IdTokenType` (2.61, empty `idToken` for
  `NoAuthorization`), `MessageContentType` (2.66, 7-bit printable ASCII for
  `ASCII`), `StatusInfoType` (2.93) and `VariableType` (2.119)
  ([#4](https://github.com/evcorehq/ocpp21types/pull/4)).
- `CustomDataType` with `vendorId` and the custom properties as JSON text,
  and an optional `CustomData` field on every class (Part 2, DataTransfer,
  section 1) ([#4](https://github.com/evcorehq/ocpp21types/pull/4)).
- Enumerations `AuthorizationStatusEnumType` (3.3) and
  `MessageFormatEnumType` (3.60, with `QRCODE`), with `IsValid`, `String`
  and `Parse<Type>` ([#4](https://github.com/evcorehq/ocpp21types/pull/4)).
- Constants for the standardized string values of Part 2 - Appendices,
  chapter 7: `IdTokenEnumStringType` (7.1),
  `ChargingLimitSourceEnumStringType` (7.2) and `ConnectorEnumStringType`
  (7.3). The fields that use them are `String20`; the list is not checked
  ([#4](https://github.com/evcorehq/ocpp21types/pull/4)).
- Primitive datatypes of Part 2, Generic, section 2.1.4: `String3` to
  `String32768` (string[0..n], valid UTF-8, at most n characters),
  `IdentifierString6` to `IdentifierString255` (identifierString[0..n], its
  character set, case-insensitive `Equal`), `Integer` (32 bit), `Decimal`
  and `DateTime` (RFC 3339 with at most 3 decimal places, Generic,
  section 3.1) ([#3](https://github.com/evcorehq/ocpp21types/pull/3)).
- `ValidationError`, `ValidationErrors`, `ErrEmptyValue` and
  `ErrInvalidValue`. `Section` names the part of Part 2, for example
  "Generic 2.1.4" ([#3](https://github.com/evcorehq/ocpp21types/pull/3)).

### Build System and CI

- Go module `github.com/evcorehq/ocpp21types` (Go 1.26), and the lint
  config, CI, Weekly, Weekly Security, Dependency Review, Go Report Card and
  Release workflows, release scripts and Makefile shared with `ocpp201types`
  ([#1](https://github.com/evcorehq/ocpp21types/pull/1)).

### Documentation

- Godoc quotes keep the "(2.1)" marker that Part 2 writes in a description
  that OCPP 2.1 added or changed
  ([#6](https://github.com/evcorehq/ocpp21types/pull/6)).
- README, AGENTS.md, CONTRIBUTING.md, CLA.md, CODE_OF_CONDUCT.md, this
  changelog and the package overview in doc.go
  ([#2](https://github.com/evcorehq/ocpp21types/pull/2)).

### Tests

- Schema conformance tests check every enumeration and every class against
  the 181 official JSON schemas of Part 3 (2025-01-23), copied into
  `testdata/schemas/`: the enumeration values, the field names, the Go type
  of each field, optional fields as pointers, and the cardinality and bounds
  that each field godoc states. They found no difference
  ([#16](https://github.com/evcorehq/ocpp21types/pull/16)).

- Fuzz tests (`tests_fuzz`, build tag `fuzz`) for every string and
  identifierString type, `Equal`, `NewInteger`, `NewDecimal`,
  `NewDateTime`, the 110 `Parse<Type>` functions and the rules of
  `ChargingSchedulePeriodType`, `VariableMonitoringType` and
  `DCChargingParametersType`; benchmarks (`tests_benchmark`, build tag
  `bench`) of the primitives and the largest classes
  ([#17](https://github.com/evcorehq/ocpp21types/pull/17)).

[Unreleased]: https://github.com/evcorehq/ocpp21types/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evcorehq/ocpp21types/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evcorehq/ocpp21types/releases/tag/v1.0.0
