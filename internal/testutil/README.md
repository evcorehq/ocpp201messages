# testutil

```go
import "github.com/evcorehq/ocpp201messages/internal/testutil"
```

Only this module can import this package.

Package testutil builds valid values of ocpp201types for the tests of the
message packages. Each function panics if the build fails, because that means a
broken test, not a broken message.

It is internal, so it is not part of the public API. Examples must not use it: a
reader of pkg.go.dev cannot import it.

## Reference

| Name | What it is |
| --- | --- |
| [`ACChargingParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ACChargingParametersType) | ACChargingParametersType returns a valid ACChargingParametersType with its required fields. |
| [`APNType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#APNType) | APNType returns a valid APNType with its required fields. |
| [`AdditionalInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#AdditionalInfoType) | AdditionalInfoType returns a valid AdditionalInfoType with its required fields. |
| [`AuthorizationData`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#AuthorizationData) |  |
| [`BenchOf`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#BenchOf) | BenchOf returns a benchmark of build with the fields that fields returns. |
| [`Build`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Build) | Build returns a function that builds a message from the fields that fields returns, and returns the error of build. |
| [`CertificateHashDataChainType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#CertificateHashDataChainType) | CertificateHashDataChainType returns a valid CertificateHashDataChainType with its required fields. |
| [`CertificateHashDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#CertificateHashDataType) | CertificateHashDataType returns a valid CertificateHashDataType with its required fields. |
| [`ChargingLimitType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ChargingLimitType) | ChargingLimitType returns a valid ChargingLimitType with its required fields. |
| [`ChargingNeedsType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ChargingNeedsType) | ChargingNeedsType returns a valid ChargingNeedsType with its required fields. |
| [`ChargingProfileCriterionType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ChargingProfileCriterionType) | ChargingProfileCriterionType returns a valid ChargingProfileCriterionType with its required fields. |
| [`ChargingProfileType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ChargingProfileType) | ChargingProfileType returns a valid ChargingProfileType with its required fields. |
| [`ChargingSchedulePeriodType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ChargingSchedulePeriodType) | ChargingSchedulePeriodType returns a valid ChargingSchedulePeriodType with its required fields. |
| [`ChargingScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ChargingScheduleType) | ChargingScheduleType returns a valid ChargingScheduleType with its required fields. |
| [`ChargingStationType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ChargingStationType) | ChargingStationType returns a valid ChargingStationType with its required fields. |
| [`ClearChargingProfileType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ClearChargingProfileType) | ClearChargingProfileType returns a valid ClearChargingProfileType with its required fields. |
| [`ClearMonitoringResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ClearMonitoringResultType) | ClearMonitoringResultType returns a valid ClearMonitoringResultType with its required fields. |
| [`ComponentType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ComponentType) | ComponentType returns a valid ComponentType with its required fields. |
| [`ComponentVariableType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ComponentVariableType) | ComponentVariableType returns a valid ComponentVariableType with its required fields. |
| [`CompositeScheduleType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#CompositeScheduleType) | CompositeScheduleType returns a valid CompositeScheduleType with its required fields. |
| [`ConsumptionCostType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ConsumptionCostType) | ConsumptionCostType returns a valid ConsumptionCostType with its required fields. |
| [`CostType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#CostType) | CostType returns a valid CostType with its required fields. |
| [`CustomDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#CustomDataType) | CustomDataType returns a valid CustomDataType with its required fields. |
| [`DCChargingParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#DCChargingParametersType) | DCChargingParametersType returns a valid DCChargingParametersType with its required fields. |
| [`DateTime`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#DateTime) | DateTime returns a valid DateTime. |
| [`Decimal`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Decimal) | Decimal returns a valid Decimal. |
| [`EVSEType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#EVSEType) | EVSEType returns a valid EVSEType with its required fields. |
| [`EventDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#EventDataType) | EventDataType returns a valid EventDataType with its required fields. |
| [`FirmwareType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#FirmwareType) | FirmwareType returns a valid FirmwareType with its required fields. |
| [`GetVariableDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#GetVariableDataType) | GetVariableDataType returns a valid GetVariableDataType with its required fields. |
| [`GetVariableResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#GetVariableResultType) | GetVariableResultType returns a valid GetVariableResultType with its required fields. |
| [`IdTokenInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#IdTokenInfoType) | IdTokenInfoType returns a valid IdTokenInfoType with its required fields. |
| [`IdTokenType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#IdTokenType) | IdTokenType returns a valid IdTokenType with its required fields. |
| [`Identifier128`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Identifier128) | Identifier128 returns a valid IdentifierString128. |
| [`Identifier20`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Identifier20) | Identifier20 returns a valid IdentifierString20. |
| [`Identifier32`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Identifier32) | Identifier32 returns a valid IdentifierString32. |
| [`Identifier36`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Identifier36) | Identifier36 returns a valid IdentifierString36. |
| [`Identifier40`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Identifier40) | Identifier40 returns a valid IdentifierString40. |
| [`Identifier50`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Identifier50) | Identifier50 returns a valid IdentifierString50. |
| [`Identifier6`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Identifier6) | Identifier6 returns a valid IdentifierString6. |
| [`Integer`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#Integer) | Integer returns the Integer for value. |
| [`LogParametersType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#LogParametersType) | LogParametersType returns a valid LogParametersType with its required fields. |
| [`LongDecimal`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#LongDecimal) | LongDecimal returns a Decimal with seven decimal places, one more than a message sent towards the Charging Station allows. |
| [`MessageContentType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#MessageContentType) | MessageContentType returns a valid MessageContentType with its required fields. |
| [`MessageInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#MessageInfoType) | MessageInfoType returns a valid MessageInfoType with its required fields. |
| [`MeterValueType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#MeterValueType) | MeterValueType returns a valid MeterValueType with its required fields. |
| [`ModemType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ModemType) | ModemType returns a valid ModemType with its required fields. |
| [`MonitoringDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#MonitoringDataType) | MonitoringDataType returns a valid MonitoringDataType with its required fields. |
| [`NetworkConnectionProfileType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#NetworkConnectionProfileType) | NetworkConnectionProfileType returns a valid NetworkConnectionProfileType with its required fields. |
| [`NoError`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#NoError) | NoError adapts a constructor that cannot fail, such as heartbeat.NewRequest, to the shape of one that can: it returns the message and a nil error. |
| [`OCSPRequestDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#OCSPRequestDataType) | OCSPRequestDataType returns a valid OCSPRequestDataType with its required fields. |
| [`RaceOf`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#RaceOf) | RaceOf returns a test that builds a message from fields, then changes the fields (worker 0) while the other workers compare the message with a second message built from new fields. |
| [`RelativeTimeIntervalType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#RelativeTimeIntervalType) | RelativeTimeIntervalType returns a valid RelativeTimeIntervalType with its required fields. |
| [`ReportDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#ReportDataType) | ReportDataType returns a valid ReportDataType with its required fields. |
| [`RequireEqual`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#RequireEqual) | RequireEqual fails the test unless got and want are deeply equal. |
| [`RequireFieldError`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#RequireFieldError) | RequireFieldError fails the test unless err holds at least one \*types.ValidationError and the Field of each one is field or a path inside it, such as "field.status" or "field\[0\]". |
| [`RequireNoError`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#RequireNoError) | RequireNoError fails the test now if err is not nil. |
| [`RunConcurrent`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#RunConcurrent) | RunConcurrent runs check raceIterations times in each of raceWorkers goroutines, and fails t with the first error that check returns. |
| [`SalesTariffEntryType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SalesTariffEntryType) | SalesTariffEntryType returns a valid SalesTariffEntryType with its required fields. |
| [`SalesTariffType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SalesTariffType) | SalesTariffType returns a valid SalesTariffType with its required fields. |
| [`SampledValueType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SampledValueType) | SampledValueType returns a valid SampledValueType with its required fields. |
| [`SetMonitoringDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SetMonitoringDataType) | SetMonitoringDataType returns a valid SetMonitoringDataType with its required fields. |
| [`SetMonitoringResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SetMonitoringResultType) | SetMonitoringResultType returns a valid SetMonitoringResultType with its required fields. |
| [`SetVariableDataType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SetVariableDataType) | SetVariableDataType returns a valid SetVariableDataType with its required fields. |
| [`SetVariableResultType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SetVariableResultType) | SetVariableResultType returns a valid SetVariableResultType with its required fields. |
| [`SignedMeterValueType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#SignedMeterValueType) | SignedMeterValueType returns a valid SignedMeterValueType with its required fields. |
| [`StatusInfoType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#StatusInfoType) | StatusInfoType returns a valid StatusInfoType with its required fields. |
| [`String1000`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String1000) | String1000 returns a valid String1000. |
| [`String10000`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String10000) | String10000 returns a valid String10000. |
| [`String128`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String128) | String128 returns a valid String128. |
| [`String16`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String16) | String16 returns a valid String16. |
| [`String20`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String20) | String20 returns a valid String20. |
| [`String25`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String25) | String25 returns a valid String25. |
| [`String2500`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String2500) | String2500 returns a valid String2500. |
| [`String255`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String255) | String255 returns a valid String255. |
| [`String32`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String32) | String32 returns a valid String32. |
| [`String50`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String50) | String50 returns a valid String50. |
| [`String500`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String500) | String500 returns a valid String500. |
| [`String512`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String512) | String512 returns a valid String512. |
| [`String5500`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String5500) | String5500 returns a valid String5500. |
| [`String5600`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String5600) | String5600 returns a valid String5600. |
| [`String64`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String64) | String64 returns a valid String64. |
| [`String8`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String8) | String8 returns a valid String8. |
| [`String800`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#String800) | String800 returns a valid String800. |
| [`TransactionType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#TransactionType) | TransactionType returns a valid TransactionType with its required fields. |
| [`TxProfile`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#TxProfile) | TxProfile returns a valid ChargingProfileType whose ChargingProfilePurpose is TxProfile, as RequestStartTransactionRequest needs (section 1.44.1). |
| [`UnitOfMeasureType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#UnitOfMeasureType) | UnitOfMeasureType returns a valid UnitOfMeasureType with its required fields. |
| [`VPNType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#VPNType) | VPNType returns a valid VPNType with its required fields. |
| [`VariableAttributeType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#VariableAttributeType) | VariableAttributeType returns a valid VariableAttributeType with its required fields. |
| [`VariableCharacteristicsType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#VariableCharacteristicsType) | VariableCharacteristicsType returns a valid VariableCharacteristicsType with its required fields. |
| [`VariableMonitoringType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#VariableMonitoringType) | VariableMonitoringType returns a valid VariableMonitoringType with its required fields. |
| [`VariableType`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil#VariableType) | VariableType returns a valid VariableType with its required fields. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/internal/testutil).
This package is part of [`ocpp201messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
