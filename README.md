# ocpp21types

[![CI](https://github.com/evcorehq/ocpp21types/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp21types/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp21types.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp21types)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp21types)](https://goreportcard.com/report/github.com/evcorehq/ocpp21types)
[![codecov](https://codecov.io/gh/evcorehq/ocpp21types/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp21types)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp21types?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Strictly validated Go types for the datatypes and enumerations of the **Open
Charge Point Protocol (OCPP) 2.1** specification, Edition 2, Part 2, with
the errata sheet 2026-09. The types teach the spec: each one carries the
name, the rules and the section of the spec in its godoc.

> **Status:** Stable - v1.0.0. The module has the primitive datatypes, all
> 121 datatypes and all 110 enumerations of Part 2, checked against the
> official JSON schemas of Part 3. [CHANGELOG.md](CHANGELOG.md) lists each
> change.

## Overview

`ocpp21types` holds the datatypes of OCPP 2.1 Part 2 and their rules,
such as `IdTokenType`, `ChargingProfileType` and `MeterValueType`, every
enumeration, such as `ConnectorStatusEnumType`, and the primitive datatypes,
such as `string[n]`, `identifierString`, `integer`, `decimal` and
`dateTime`. It holds nothing else.

Each library of this project follows one part of the spec. A rule belongs
only to the library of the part that states it:

| Library | Part of the spec |
|---|---|
| [`ocpp21types`](https://github.com/evcorehq/ocpp21types) | OCPP 2.1 Part 2: datatypes, enumerations and primitive datatypes |
| OCPP 2.1 message library (not yet started) | OCPP 2.1 Part 2: messages and the rules of their fields |
| OCPP-J 2.1 library (not yet started) | OCPP 2.1 Part 4: JSON encoding, schemas and `CALLERROR` |
| [`ocpp201types`](https://github.com/evcorehq/ocpp201types) | OCPP 2.0.1 |
| [`ocpp16types`](https://github.com/evcorehq/ocpp16types), [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages), [`ocpp16j`](https://github.com/evcorehq/ocpp16j) | OCPP 1.6 |

The spec source is the repository
[`aasanchez/ocpp.md`](https://github.com/aasanchez/ocpp.md): `OCPP21.md`
and the PDFs and JSON schemas in `spec.d/2.1/`. Where this library and the
spec disagree, the spec wins: open an issue.

The package has **zero external dependencies**: it uses only the Go standard
library.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI also tests the latest
  Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp21types
```

Up to v1.0.0, the module path was `github.com/aasanchez/ocpp21types`. From
v1.1.0 it is `github.com/evcorehq/ocpp21types`; the API is the same.

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/). v1.0.0
is the first stable release. The module path has no major-version
suffix: it stays `github.com/evcorehq/ocpp21types`.

## Usage

The examples import the package with the `types` alias:

```go
import types "github.com/evcorehq/ocpp21types"
```

### Primitive datatypes

Each constructor checks the rules of Part 2, Generic, section 2.1.4, and
returns the value or an error:

```go
idToken, err := types.NewIdentifierString36("04A1B2C3")
if err != nil {
    return err
}

timestamp, err := types.NewDateTime("2024-01-15T10:30:00.123Z")
if err != nil {
    return err
}
```

An identifierString is case-insensitive. Compare two values with `Equal`,
not `==`:

```go
upper, _ := types.NewIdentifierString36("04A1B2C3")
lower, _ := types.NewIdentifierString36("04a1b2c3")
upper.Equal(lower) // true
```

### Datatypes

Each class has one constructor that takes a `<Class>Fields` struct of
validated values and checks the rules of its section:

```go
idToken, err := types.NewIdentifierString255("04A1B2C3")
if err != nil {
    return err
}

tokenType, err := types.NewString20(types.IdTokenEnumStringTypeISO14443)
if err != nil {
    return err
}

token, err := types.NewIdTokenType(types.IdTokenTypeFields{
    IdToken:        idToken,
    Type:           tokenType,
    AdditionalInfo: nil,
    CustomData:     nil,
})
```

Enumerations have typed constants and a `Parse<Type>` function that
matches the spec spelling exactly:

```go
format, err := types.ParseMessageFormatEnumType("UTF8") // MessageFormatEnumTypeUTF8
```

OCPP 2.1 turned three enumerations into strings "for more flexibility"
(Part 2 - Appendices, chapter 7). Their fields are `String20`, and untyped
constants hold the standardized values, for example
`IdTokenEnumStringTypeISO14443`. Other values are allowed. Chapter 7 also
lists the standardized values of `signingMethod` (`String50`).

### Errors

Every validation failure is a `*ValidationError`. It wraps `ErrEmptyValue`
or `ErrInvalidValue`, and holds the OCPP type, the rejected value, the rule
in the words of the spec and the section:

```go
_, err := types.NewDateTime("2024-01-15T10:30:00.1234Z")
if validationErr, ok := errors.AsType[*types.ValidationError](err); ok {
    fmt.Println(validationErr.Rule)
    // The number of decimal places SHALL NOT exceed the maximum of 3.
    fmt.Println(validationErr.Section)
    // Generic 3.1
}
```

A constructor that checks several rules joins one `*ValidationError` for
each rule that fails. `types.ValidationErrors(err)` returns all of them. The
error text gives the length of the rejected value, never the value, so an
idToken does not reach the logs.

## Design Principles

The design is the one of `ocpp16types` v1.0.1:

- **Spec first.** Every rule cites its section of OCPP 2.1 Edition 2,
  Part 2. A rule that the spec text only implies is not checked.
- **One constructor per class.** `New<Class>(<Class>Fields)` takes validated
  values and returns an immutable value.
- **One pattern per kind of type.** Every enumeration has typed constants,
  `IsValid`, `String` and `Parse<Type>`. Every string length that the spec
  uses has its own named type.
- **Report, do not decide.** A constructor returns a `*ValidationError` that
  wraps `ErrEmptyValue` or `ErrInvalidValue`. The package never panics, logs
  or exits.
- **`customData` on every class.** Part 2 leaves it out of the field tables,
  but the JSON schemas allow it on every type (Part 2, DataTransfer, section 1),
  so every class has an optional `CustomData` field.
- **Minimal API.** The package exports only what the spec needs.

## Spec Coverage

### Primitive datatypes (Generic, section 2.1.4)

| Spec type | Go type | Rules checked |
|---|---|---|
| `string[0..n]` | `String3`, `String8`, `String16`, `String20`, `String25`, `String32`, `String48`, `String50`, `String60`, `String64`, `String80`, `String88`, `String100`, `String128`, `String160`, `String200`, `String255`, `String256`, `String500`, `String512`, `String800`, `String1000`, `String1024`, `String2000`, `String2500`, `String5500`, `String10000`, `String11000`, `String17000`, `String18000`, `String32768` | Valid UTF-8; at most n characters |
| `identifierString[0..n]` | `IdentifierString6`, `IdentifierString20`, `IdentifierString32`, `IdentifierString36`, `IdentifierString40`, `IdentifierString50`, `IdentifierString128`, `IdentifierString255` | Only `a-z`, `A-Z`, `0-9`, `*-_=:+\|@.`; at most n characters; case-insensitive `Equal` |
| `integer` | `Integer` | 32 bit (31 bit resolution, 1 sign bit) |
| `decimal` | `Decimal` | Decimal notation; exact value |
| `dateTime` | `DateTime` | RFC 3339; at most 3 decimal places (Generic, section 3.1) |

The lengths are the ones that the datatypes of Part 2 use. `passwordString`
and `AnyType` get no type: no datatype uses them. A `boolean` field is a Go
`bool`. The rule of
`decimal` on six decimal places applies only to messages sent to the
Charging Station, so the message library checks it. The text rules of
`integer` (no leading zeros, no plus sign) apply to the JSON text, so the
OCPP-J library checks them.

### Datatypes (Part 2, Datatypes)

| Spec type | Section | Rules checked besides the field types |
|---|---|---|
| `AbsolutePriceScheduleType` | 2.1 | `priceScheduleID` >= 0; `priceRuleStacks` has 1 to 1024 items, each valid; at most 10 `taxRules` and 5 `additionalSelectedServices`, each valid; nested `overstayRuleList` valid |
| `ACChargingParametersType` | 2.2 | None |
| `AdditionalInfoType` | 2.3 | None |
| `AdditionalSelectedServicesType` | 2.4 | None |
| `AddressType` | 2.5 | None |
| `APNType` | 2.6 | `apnAuthentication` required |
| `AuthorizationData` | 2.7 | Nested `idToken` and `idTokenInfo` valid |
| `BatteryDataType` | 2.8 | `evseId` >= 0; `soC` and `soH` 0 to 100 |
| `CertificateHashDataChainType` | 2.9 | `certificateType` required; nested `certificateHashData` valid; at most 4 `childCertificateHashData` items, each valid |
| `CertificateHashDataType` | 2.10 | `hashAlgorithm` required |
| `CertificateStatusRequestInfoType` | 2.11 | `source` required; `urls` has 1 to 5 items; nested `certificateHashData` valid |
| `CertificateStatusType` | 2.12 | `source` and `status` required; nested `certificateHashData` valid |
| `ChargingLimitType` | 2.13 | None; `chargingLimitSource` is a `String20` (Appendices 7.2) |
| `ChargingNeedsType` | 2.14 | `requestedEnergyTransfer` required; each `availableEnergyTransfer` item, `controlMode` and `mobilityNeedsMode` in their enumerations; nested parameters and `evEnergyOffer` valid |
| `ChargingPeriodType` | 2.15 | Each `dimensions` item valid |
| `ChargingProfileCriterionType` | 2.16 | `chargingProfilePurpose`, when set, in its enumeration; `stackLevel` >= 0; at most 4 `chargingLimitSource` items |
| `ChargingProfileType` | 2.17 | `stackLevel` >= 0; `chargingProfilePurpose` and `chargingProfileKind` required; `recurrencyKind`, when set, in its enumeration; `chargingSchedule` has 1 to 3 items, each valid; more than one schedule only for `TxProfile`; a non-zero `randomizedDelay` only for `TxProfile` and `TxDefaultProfile` |
| `ChargingSchedulePeriodType` | 2.18 | `numberPhases` 0 to 3; `phaseToUse` 1 to 3 and only with `numberPhases` 1; `dischargeLimit`, `dischargeLimit_L2` and `dischargeLimit_L3` <= 0; `operationMode`, when set, in its enumeration; `v2xFreqWattCurve` and `v2xSignalWattCurve` have 2 to 20 items when used; `v2xFreqWattCurve` present when `operationMode` is `LocalFrequency` |
| `ChargingScheduleType` | 2.19 | `chargingRateUnit` required; `signatureId` and `randomizedDelay` >= 0; `chargingSchedulePeriod` has 1 to 1024 items, each valid; `chargingRateUnit` W when a period has `operationMode` `LocalFrequency` (2.18); nested `salesTariff`, `absolutePriceSchedule` and `priceLevelSchedule` valid |
| `ChargingScheduleUpdateType` | 2.20 | `dischargeLimit`, `dischargeLimit_L2` and `dischargeLimit_L3` <= 0 |
| `ChargingStationType` | 2.21 | None |
| `ClearChargingProfileType` | 2.22 | `evseId` and `stackLevel` >= 0; `chargingProfilePurpose`, when set, in its enumeration |
| `ClearMonitoringResultType` | 2.23 | `status` required; `id` >= 0 |
| `ClearTariffsResultType` | 2.24 | `status` required |
| `ComponentType` | 2.25 | `evse`, when set, is a valid `EVSEType` |
| `ComponentVariableType` | 2.26 | None |
| `CompositeScheduleType` | 2.27 | `evseId` >= 0; `chargingRateUnit` required; `chargingSchedulePeriod` has at least one item, each valid; `chargingRateUnit` W when a period has `operationMode` `LocalFrequency` (2.18) |
| `ConstantStreamDataType` | 2.28 | `id` and `variableMonitoringId` >= 0; nested `params` valid |
| `ConsumptionCostType` | 2.29 | `cost` has 1 to 3 items, each valid |
| `CostDetailsType` | 2.30 | Each `chargingPeriods` item valid; nested `totalCost` valid |
| `CostDimensionType` | 2.31 | `type` required |
| `CostType` | 2.32 | `costKind` required; `amountMultiplier` -3 to 3 |
| `CustomDataType` | DataTransfer 1, Part 3 schema | None; custom properties are kept as JSON text |
| `DCChargingParametersType` | 2.33 | `stateOfCharge`, `fullSoC` and `bulkSoC` 0 to 100 |
| `DERChargingParametersType` | 2.34 | Each item of `evSupportedDERControl` and `evIslandingDetectionMethod` in its enumeration; every decimal field >= 0 (section note) |
| `DERCurveGetType` | 2.35 | `curveType` required; nested `curve` valid; `curve` has `startTime` and `duration` unless `isDefault` (2.37: "Only absent when default is true") |
| `DERCurvePointsType` | 2.36 | None |
| `DERCurveType` | 2.37 | `priority` >= 0; `yUnit` required; nested `voltageParams` valid; `curveData` has 1 to 10 items |
| `EnterServiceGetType` | 2.38 | Nested `enterService` valid |
| `EnterServiceType` | 2.39 | `priority` >= 0 |
| `EVAbsolutePriceScheduleEntryType` | 2.40 | `evPriceRule` has 1 to 8 items |
| `EVAbsolutePriceScheduleType` | 2.41 | `evAbsolutePriceScheduleEntries` has 1 to 1024 items, each valid |
| `EVEnergyOfferType` | 2.42 | Nested `evPowerSchedule` and `evAbsolutePriceSchedule` valid |
| `EventDataType` | 2.43 | `eventId`, `cause`, `variableMonitoringId` and `severity` >= 0; `trigger` and `eventNotificationType` required |
| `EVPowerScheduleEntryType` | 2.44 | None |
| `EVPowerScheduleType` | 2.45 | `evPowerScheduleEntries` has 1 to 1024 items |
| `EVPriceRuleType` | 2.46 | None |
| `EVSEType` | 2.47 | `id` > 0; `connectorId` >= 0 |
| `FirmwareType` | 2.48 | None |
| `FixedPFGetType` | 2.49 | Nested `fixedPF` valid |
| `FixedPFType` | 2.50 | `priority` >= 0; `displacement` 0 to 1 ("as value between 0..1") |
| `FixedVarGetType` | 2.51 | Nested `fixedVar` valid |
| `FixedVarType` | 2.52 | `priority` >= 0; `unit` required; `setpoint` -100 to 100 ("signed percentage") |
| `FreqDroopGetType` | 2.53 | Nested `freqDroop` valid |
| `FreqDroopType` | 2.54 | `priority` >= 0 |
| `GetVariableDataType` | 2.55 | `attributeType`, when set, in its enumeration |
| `GetVariableResultType` | 2.56 | `attributeStatus` required; `attributeValue` present when `attributeStatus` is `Accepted` |
| `GradientGetType` | 2.57 | Nested `gradient` valid |
| `GradientType` | 2.58 | `priority` >= 0; `gradient` and `softGradient` 0 to 100 (errata 2026-09, item 2.27) |
| `HysteresisType` | 2.59 | None |
| `IdTokenInfoType` | 2.60 | `status` required; `chargingPriority` -9 to 9; each `evseId` >= 0; `language2` only with `language1` and different from it; nested `groupIdToken` and `personalMessage` valid |
| `IdTokenType` | 2.61 | `idToken` empty when `type` is `NoAuthorization` (Appendices 7.1) |
| `LimitAtSoCType` | 2.62 | `soc` 0 to 100 |
| `LimitMaxDischargeGetType` | 2.63 | Nested `limitMaxDischarge` valid |
| `LimitMaxDischargeType` | 2.64 | `priority` >= 0; `pctMaxDischargePower` 0 to 100; nested `powerMonitoringMustTrip` valid |
| `LogParametersType` | 2.65 | None |
| `MessageContentType` | 2.66 | `format` required; `content` 7-bit printable ASCII when `format` is `ASCII` (3.60) |
| `MessageInfoType` | 2.67 | `id` >= 0; `priority` required; `state`, when set, in its enumeration; nested `message` valid; at most 4 `messageExtra` items, each valid |
| `MeterValueType` | 2.68 | At least one `sampledValue` item, each valid |
| `ModemType` | 2.69 | None |
| `MonitoringDataType` | 2.70 | `variableMonitoring` has at least one item, each valid |
| `NetworkConnectionProfileType` | 2.71 | `ocppInterface` and `ocppTransport` required; `ocppVersion`, when set, in its enumeration; `ocppTransport` is not `SOAP` (3.72); `securityProfile` >= 0; nested `vpn` and `apn` valid |
| `OCSPRequestDataType` | 2.72 | `hashAlgorithm` required |
| `OverstayRuleListType` | 2.73 | `overstayRule` has 1 to 5 items |
| `OverstayRuleType` | 2.74 | None |
| `PeriodicEventStreamParamsType` | 2.75 | `interval` and `values` >= 0 |
| `PriceLevelScheduleEntryType` | 2.76 | `priceLevel` >= 0 |
| `PriceLevelScheduleType` | 2.77 | `priceScheduleId` and `numberOfPriceLevels` >= 0; `priceLevelScheduleEntries` has 1 to 100 items, each valid |
| `PriceRuleStackType` | 2.78 | `priceRule` has 1 to 8 items, each valid |
| `PriceRuleType` | 2.79 | `carbonDioxideEmission` >= 0; `renewableGenerationPercentage` 0 to 100 |
| `PriceType` | 2.80 | `exclTax` or `inclTax` present (class text); at most 5 `taxRates`, each valid |
| `RationalNumberType` | 2.81 | None |
| `ReactivePowerParamsType` | 2.82 | None |
| `RelativeTimeIntervalType` | 2.83 | None |
| `ReportDataType` | 2.84 | `variableAttribute` has 1 to 4 items, each valid; nested `variableCharacteristics` valid |
| `SalesTariffEntryType` | 2.85 | `ePriceLevel` >= 0; at most 3 `consumptionCost` items, each valid |
| `SalesTariffType` | 2.86 | `id` and `numEPriceLevels` >= 0; `salesTariffEntry` has 1 to 1024 items, each valid |
| `SampledValueType` | 2.87 | `measurand`, `context`, `phase` and `location`, when set, in their enumerations |
| `SetMonitoringDataType` | 2.88 | `id` >= 0; `type` required; `severity` 0 to 9; nested `periodicEventStream` valid |
| `SetMonitoringResultType` | 2.89 | `id` >= 0 and set only when `status` is `Accepted`; `status` and `type` required; `severity` 0 to 9 |
| `SetVariableDataType` | 2.90 | `attributeType`, when set, in its enumeration |
| `SetVariableResultType` | 2.91 | `attributeStatus` required; `attributeType`, when set, in its enumeration |
| `SignedMeterValueType` | 2.92 | None |
| `StatusInfoType` | 2.93 | None |
| `StreamDataElementType` | 2.94, errata 2.29 | None |
| `TariffAssignmentType` | 2.95 | `tariffKind` required; each `evseIds` item >= 0 |
| `TariffConditionsFixedType` | 2.96 | At most 7 `dayOfWeek` items, each in its enumeration; `evseKind`, when set, in its enumeration; `startTimeOfDay` and `endTimeOfDay` match "hh:mm", `validFromDate` and `validToDate` match "yyyy-mm-dd" (spec regex) |
| `TariffConditionsType` | 2.97 | At most 7 `dayOfWeek` items, each in its enumeration; `evseKind`, when set, in its enumeration; `startTimeOfDay` and `endTimeOfDay` match "hh:mm", `validFromDate` and `validToDate` match "yyyy-mm-dd" (spec regex) |
| `TariffEnergyPriceType` | 2.98 | Nested `conditions` valid |
| `TariffEnergyType` | 2.99 | `prices` has at least one item, each valid; at most 5 `taxRates`, each valid |
| `TariffFixedPriceType` | 2.100 | Nested `conditions` valid |
| `TariffFixedType` | 2.101 | `prices` has at least one item, each valid; at most 5 `taxRates`, each valid |
| `TariffTimePriceType` | 2.102 | Nested `conditions` valid |
| `TariffTimeType` | 2.103 | `prices` has at least one item, each valid; at most 5 `taxRates`, each valid |
| `TariffType` | 2.104 | At most 10 `description` items, each valid; nested prices and costs valid |
| `TaxRateType` | 2.105 | `stack` >= 0 |
| `TaxRuleType` | 2.106 | `taxRuleID` >= 0 |
| `TotalCostType` | 2.107 | `typeOfCost` required; nested prices and `total` valid |
| `TotalPriceType` | 2.108 | `exclTax` or `inclTax` present ("Can be absent if inclTax is present") |
| `TotalUsageType` | 2.109 | None |
| `TransactionLimitType` | 2.110 | `maxSoC` 0 to 100 |
| `TransactionType` | 2.111 | `chargingState`, `stoppedReason` and `operationMode`, when set, in their enumerations; nested `transactionLimit` valid |
| `UnitOfMeasureType` | 2.112 | None |
| `V2XChargingParametersType` | 2.113 | `targetSoC` 0 to 100; every decimal field >= 0 except the five energy requests (class text) |
| `V2XFreqWattPointType` | 2.114 | None |
| `V2XSignalWattPointType` | 2.115 | None |
| `VariableAttributeType` | 2.116 | `value` present unless `mutability` is `WriteOnly` |
| `VariableCharacteristicsType` | 2.117 | `dataType` required; `maxElements` >= 1; `valuesList` present when `dataType` is `OptionList`, `MemberList` or `SequenceList` |
| `VariableMonitoringType` | 2.118 | `id` >= 0; `type` and `eventNotificationType` required; `severity` 0 to 9 |
| `VariableType` | 2.119 | None |
| `VoltageParamsType` | 2.120 | `powerDuringCessation`, when set, in its enumeration; `hv10MinMeanValue` and `hv10MinMeanTripDelay` both present or both absent |
| `VPNType` | 2.121 | `type` required |

Every class has an optional `CustomData` field. An empty optional list is
the same as an absent one: the JSON schemas give every optional list at
least one item.

`String()` hides the values of passwords, PINs and keys (`apnPassword`,
`simPin`, the `password` and `key` of `VPNType`, `basicAuthPassword`), so
that debugging output does not leak them. The accessors return them.

Rules that depend on a message field are left to the message library, for
example "Required when UpdateType is Full" (`AuthorizationData`). So are
rules that depend on the session or on the configuration, such as
`evMaxPower` "Required for DC charging" (`DCChargingParametersType`), the
`ChargingProfileEntries.maxLimit` bound on `chargingProfileId`
(`ChargingProfileCriterionType`), `salesTariff` "Only used in ISO 15118-2
sessions" and the choice of `absolutePriceSchedule` or `priceLevelSchedule`
(`ChargingScheduleType`), and the `ACPhaseSwitchingSupported` condition on
`phaseToUse` (`ChargingSchedulePeriodType`).

The time and date fields of `TariffConditionsType` and
`TariffConditionsFixedType` have the spec type `string` with no length, so
they are Go `string` values. The package checks them against the regex of
the spec.

Not checked, because the spec describes the value but states no rule a
type library can check: RFC 5646 language codes, the hexadecimal form of
ISO 14443 and ISO 15693 tokens, the content of `HTML` and `URI`
messages, the hexadecimal form of certificate hashes and serial numbers,
the Base64 form of signed meter values, ISO 4217 currency codes, ISO
639 language codes and the URN form of `priceAlgorithm`. Advice such as
"should" and "strongly advised" is not checked.

### Enumerations (Part 2, Enumerations)

| Spec type | Section |
|---|---|
| `APNAuthenticationEnumType` | 3.1 |
| `AttributeEnumType` | 3.2 |
| `AuthorizationStatusEnumType` | 3.3 |
| `AuthorizeCertificateStatusEnumType` | 3.4 |
| `BatterySwapEventEnumType` | 3.5 |
| `BootReasonEnumType` | 3.6 |
| `CancelReservationStatusEnumType` | 3.7 |
| `CertificateActionEnumType` | 3.8 |
| `CertificateSignedStatusEnumType` | 3.9 |
| `CertificateSigningUseEnumType` | 3.10 |
| `CertificateStatusEnumType` | 3.11 |
| `CertificateStatusSourceEnumType` | 3.12 |
| `ChangeAvailabilityStatusEnumType` | 3.13 |
| `ChargingProfileKindEnumType` | 3.14 |
| `ChargingProfilePurposeEnumType` | 3.15 |
| `ChargingProfileStatusEnumType` | 3.16 |
| `ChargingRateUnitEnumType` | 3.17 |
| `ChargingStateEnumType` | 3.18 |
| `ClearCacheStatusEnumType` | 3.19 |
| `ClearChargingProfileStatusEnumType` | 3.20 |
| `ClearMessageStatusEnumType` | 3.21 |
| `ClearMonitoringStatusEnumType` | 3.22 |
| `ComponentCriterionEnumType` | 3.23 |
| `ConnectorStatusEnumType` | 3.24 |
| `ControlModeEnumType` | 3.25 |
| `CostDimensionEnumType` | 3.26 |
| `CostKindEnumType` | 3.27 |
| `CustomerInformationStatusEnumType` | 3.28 |
| `DataEnumType` | 3.29 |
| `DataTransferStatusEnumType` | 3.30 |
| `DayOfWeekEnumType` | 3.31 |
| `DeleteCertificateStatusEnumType` | 3.32 |
| `DERControlEnumType` | 3.33 |
| `DERControlStatusEnumType` | 3.34 |
| `DERUnitEnumType` | 3.35 |
| `DisplayMessageStatusEnumType` | 3.36 |
| `EnergyTransferModeEnumType` | 3.37 |
| `EventNotificationEnumType` | 3.38 |
| `EventTriggerEnumType` | 3.39 |
| `EvseKindEnumType` | 3.40 |
| `FirmwareStatusEnumType` | 3.41 |
| `GenericDeviceModelStatusEnumType` | 3.42 |
| `GenericStatusEnumType` | 3.43 |
| `GetCertificateIdUseEnumType` | 3.44 |
| `GetCertificateStatusEnumType` | 3.45 |
| `GetChargingProfileStatusEnumType` | 3.46 |
| `GetDisplayMessagesStatusEnumType` | 3.47 |
| `GetInstalledCertificateStatusEnumType` | 3.48 |
| `GetVariableStatusEnumType` | 3.49 |
| `GridEventFaultEnumType` | 3.50 |
| `HashAlgorithmEnumType` | 3.51 |
| `InstallCertificateStatusEnumType` | 3.52 |
| `InstallCertificateUseEnumType` | 3.53 |
| `IslandingDetectionEnumType` | 3.54 |
| `Iso15118EVCertificateStatusEnumType` | 3.55 |
| `LocationEnumType` | 3.56 |
| `LogEnumType` | 3.57 |
| `LogStatusEnumType` | 3.58 |
| `MeasurandEnumType` | 3.59 |
| `MessageFormatEnumType` | 3.60 |
| `MessagePriorityEnumType` | 3.61 |
| `MessageStateEnumType` | 3.62 |
| `MessageTriggerEnumType` | 3.63 |
| `MobilityNeedsModeEnumType` | 3.64 |
| `MonitorEnumType` | 3.65 |
| `MonitoringBaseEnumType` | 3.66 |
| `MonitoringCriterionEnumType` | 3.67 |
| `MutabilityEnumType` | 3.68 |
| `NotifyAllowedEnergyTransferStatusEnumType` | 3.69 |
| `NotifyEVChargingNeedsStatusEnumType` | 3.70 |
| `OCPPInterfaceEnumType` | 3.71 |
| `OCPPTransportEnumType` | 3.72 |
| `OCPPVersionEnumType` | 3.73 |
| `OperationalStatusEnumType` | 3.74 |
| `OperationModeEnumType` | 3.75 |
| `PaymentStatusEnumType` | 3.76 |
| `PhaseEnumType` | 3.77 |
| `PowerDuringCessationEnumType` | 3.78 |
| `PreconditioningStatusEnumType` | 3.79 |
| `PriorityChargingStatusEnumType` | 3.80 |
| `PublishFirmwareStatusEnumType` | 3.81 |
| `ReadingContextEnumType` | 3.82 |
| `ReasonEnumType` | 3.83 |
| `RecurrencyKindEnumType` | 3.84 |
| `RegistrationStatusEnumType` | 3.85 |
| `ReportBaseEnumType` | 3.86 |
| `RequestStartStopStatusEnumType` | 3.87 |
| `ReservationUpdateStatusEnumType` | 3.88 |
| `ReserveNowStatusEnumType` | 3.89 |
| `ResetEnumType` | 3.90 |
| `ResetStatusEnumType` | 3.91 |
| `SendLocalListStatusEnumType` | 3.92 |
| `SetMonitoringStatusEnumType` | 3.93 |
| `SetNetworkProfileStatusEnumType` | 3.94 |
| `SetVariableStatusEnumType` | 3.95 |
| `TariffChangeStatusEnumType` | 3.96 |
| `TariffClearStatusEnumType` | 3.97 |
| `TariffCostEnumType` | 3.98 |
| `TariffGetStatusEnumType` | 3.99 |
| `TariffKindEnumType` | 3.100 |
| `TariffSetStatusEnumType` | 3.101 |
| `TransactionEventEnumType` | 3.102 |
| `TriggerMessageStatusEnumType` | 3.103 |
| `TriggerReasonEnumType` | 3.104 |
| `UnlockStatusEnumType` | 3.105 |
| `UnpublishFirmwareStatusEnumType` | 3.106 |
| `UpdateEnumType` | 3.107 |
| `UpdateFirmwareStatusEnumType` | 3.108 |
| `UploadLogStatusEnumType` | 3.109 |
| `VPNEnumType` | 3.110 |

The table lists all 110 enumerations of section 3. Their values match the
JSON schemas of Part 3.

`OCPPTransportEnumType` accepts `SOAP`, because section 3.72 and the JSON
schemas list it. `NetworkConnectionProfileType` checks the sentence "SOAP is
currently not a valid value for OCPP 2.0".

`DERControlEnumType` accepts `PowerMonitoringMustTrip`. Errata 2026-09, item
2.30, marks it "Not valid as a DER control!" but keeps it in the
enumeration.

### Standardized string values (Part 2 - Appendices, chapter 7)

| Spec name | Section | Go constants |
|---|---|---|
| `IdTokenEnumStringType` | 7.1 | `IdTokenEnumStringType<Value>`, 11 values |
| `ChargingLimitSourceEnumStringType` | 7.2 | `ChargingLimitSourceEnumStringType<Value>`, 4 values |
| `ConnectorEnumStringType` | 7.3 | `ConnectorEnumStringType<Value>`, 33 values |
| `SigningMethodEnumStringType` | 7.4 | `SigningMethodEnumStringType<Value>`, 7 values |

The fields that use them are `string[0..20]`, and `signingMethod` is
`string[0..50]`. The package does not check
that a value is in the list: the spec allows other values. The constants
drop the `-` of a value from the Go name, for example
`ConnectorEnumStringTypeCGBTDC` is `cGBT-DC`.

The other datatypes arrive in the next pull requests.

## Development

### Commands

The `Makefile` is the same in `ocpp16types`, `ocpp16messages`, `ocpp16j`,
`ocpp201types` and `ocpp21types`.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test               # Coverage run of every level, then the fuzzers
make check              # Lint, unit and functional tests, build: what CI checks
make test-unit          # Unit tests only (*_test.go)
make test-functional    # Functional tests only (*_functional_test.go)
make test-race          # Every level with the race detector
make test-coverage      # Every level under -race, each package held to its floor
make test-coverage-html # HTML coverage report, in reports/coverage.html
make test-example       # Example tests (the godoc examples)
make test-fuzz          # Each fuzz target for FUZZ_TIME (default 5s)
make test-bench         # Benchmarks, in reports/bench.txt
make lint               # golangci-lint, go vet (also GOARCH=386), test levels
make lint-md            # markdownlint on every Markdown file
make format             # gci, gofumpt, golines and gofmt
make api-diff           # Exported API changes compared with origin/main
make release-check      # Exported API changes since the latest release
make pkgsite            # Local documentation server on port 8080
```

### Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The test level of a file
comes from its name and its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples, fuzz targets and benchmarks are unit tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. Here they read source or `testdata`
  files from disk.

Fuzz targets and benchmarks sit beside the code they test. Plain
`go test ./...` runs every level, and each fuzz target over its seeds and
over the crashers saved in `testdata/fuzz/`. `make test-fuzz` fuzzes each
target for `FUZZ_TIME`; `make test-bench` runs the benchmarks.

CI runs every level once under the race detector, holds each package to
90% statement coverage, and checks the level of each test file. The
Weekly workflow fuzzes and benchmarks.

The fuzz targets (`fuzz_*_test.go`) check each constructor that reads text
or a number against an independent rule: every `String<N>` (valid UTF-8, at
most N characters), every `IdentifierString<N>` (the identifierString
character set, at most N characters) and its case-insensitive `Equal`,
`NewInteger` (32-bit range), `NewDecimal` (decimal notation), `NewDateTime`
(RFC 3339 with at most 3 fraction digits) and every `Parse<Type>` function
of the 110 enumerations. Three class fuzzers check the rules of
`ChargingSchedulePeriodType` (`numberPhases`, `phaseToUse`,
`dischargeLimit`), `VariableMonitoringType` (`severity`) and
`DCChargingParametersType` (state of charge). On an error, every
constructor must return the zero value and only `ErrEmptyValue` or
`ErrInvalidValue`. The benchmarks (`bench_*_test.go`) cover the primitive
constructors, `Equal`, `String`, a `Parse<Type>` function and the
constructors of the largest classes.

The functional tests include schema conformance tests
(`schema_conformance_functional_test.go`). They read the 181 official JSON
schemas of OCPP 2.1 from `testdata/schemas` (the 2025-01-23 files, copied
unchanged) and check that:

- each definition says the same in the schema and in the package;
- the package has the same 110 enumerations, with the same values;
- the package has the same 122 classes, with the same fields, Go types,
  cardinality and string lengths.

The schemas name Edition 1. The package follows the text of Edition 2. The
tests found no difference between the two for the datatypes and
enumerations.

### CI

GitHub Actions runs these workflows. They are the same as in `ocpp201types`,
except for the module name.

| Workflow | When it runs |
|---|---|
| CI | Every pull request to `main` and every push to `main` |
| Dependency Review | Every pull request |
| Weekly Security (`govulncheck`, `go mod verify`) | Every pull request, every push to `main`, Sundays 06:00 UTC |
| Weekly (tests on Linux, macOS and Windows; fuzz and benchmarks) | Every push to `main`, Sundays 06:00 UTC, on demand |
| Go Report Card | Every tag |
| Release | Every pushed `v*` tag |

The CI workflow has these jobs:

1. Module hygiene: `go mod verify`, and `go mod tidy` must change nothing.
2. Test, with two Go versions: `oldstable` (the `go.mod` minimum) and `stable`.
   Every test level once under the race detector, each package held to its
   coverage floor (`make test-coverage`); Codecov upload on `stable`. Codecov
   requires 100% coverage of the project and of each patch.
3. `golangci-lint` v2.15.0. It runs staticcheck.
4. `go vet`, then again with `GOARCH=386`, so the code also compiles where `int`
   has 32 bits. Then the test-levels check (`make lint-levels`).
5. Docs smoke: the example tests and markdownlint.
6. API diff: compares the exported API with the base commit, using `apidiff`. An
   incompatible change fails the job unless a commit declares it breaking
   (`type!:` or a `BREAKING CHANGE:` footer).
7. Required checks: passes only when every job above passes.

A new push to a pull request cancels the runs that are still in progress for
the older commit. Runs on `main` are never cancelled. Every action is pinned
to a commit SHA, and golangci-lint and apidiff are pinned to fixed versions.

### Project Structure

```text
ocpp21types/
├── *.go                  # One file per type (source + _test.go)
├── doc.go                # Package-level godoc
├── enum.go               # Shared Parse<Type> logic for enumerations
├── errors.go             # ValidationError and sentinel errors
├── docs/testing.md       # Testing policy
├── .github/workflows/    # CI configuration
├── scripts/              # CI helper scripts
├── Makefile              # Build, test, lint, format targets
├── golangci.yml          # Linter configuration
├── codecov.yml           # Coverage thresholds
├── CHANGELOG.md          # Changes in each release
├── CONTRIBUTING.md       # Contribution guidelines
├── CLA.md                # Contributor License Agreement
└── LICENSE               # MIT
```

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21types), or run a
local pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/evcorehq/ocpp21types`.

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/evcorehq/ocpp21types/security). Do not open a
public issue for it.

The package checks every value when it is built, and its values are
immutable. It never panics, logs or exits: a constructor reports each rule
that the input breaks as an error, and your application decides what to do.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.
[AGENTS.md](AGENTS.md) lists the tools, the commands and the rules of the
project, for people and coding agents.

## Changelog

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release, with the
breaking changes and how to upgrade.

## License

[MIT](LICENSE). Copyright (c) 2026 Alexis Sánchez.

Contributions are accepted under the
[Contributor License Agreement](CLA.md).
