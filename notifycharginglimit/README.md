# notifycharginglimit

```go
import "github.com/evcorehq/ocpp201messages/notifycharginglimit"
```

Package notifycharginglimit implements the OCPP 2.0.1 NotifyChargingLimit
message (Part 2, Messages, section 1.33): NotifyChargingLimitRequest and
NotifyChargingLimitResponse.

The request goes from the Charging Station to the CSMS. It reports a charging
limit set by an external system.

NotifyChargingLimitRequest (section 1.33.1): "The message
NotifyChargingLimitRequest can be used to communicate a charging limit, set by
an external system on the Charging Station (Not installed by the CSO via
SetChargingProfileRequest), to the CSMS."

NotifyChargingLimitResponse (section 1.33.2): "The NotifyChargingLimitResponse
message is sent by the CSMS to the Charging Station in response to a
NotifyChargingLimitsRequest. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
chargingLimit, err := types.NewChargingLimitType(
    types.ChargingLimitTypeFields{
        ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
        IsGridCritical:      nil,
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifycharginglimit.NewRequest(
    notifycharginglimit.RequestFields{
        EvseId:           nil,
        ChargingLimit:    chargingLimit,
        ChargingSchedule: nil,
        CustomData:       nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("chargingLimit:", request.ChargingLimit())
```

Output:

```text
chargingLimit: ChargingLimitType{chargingLimitSource: EMS}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0..1. Spec: "Optional. The charging schedule contained in this notification applies to an EVSE. evseId must be > 0." |
| `ChargingLimit` | `types.ChargingLimitType` | ChargingLimit is chargingLimit, [types.ChargingLimitType], 1..1. Spec: "Required. This contains the source of the charging limit and whether it is grid critical." |
| `ChargingSchedule` | `[]types.ChargingScheduleType` | ChargingSchedule is chargingSchedule, [types.ChargingScheduleType], 0..\*. Spec: "Optional. Contains limits for the available power or current over time, as set by the external source." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit#Request) | Request is the OCPP 2.0.1 NotifyChargingLimitRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit#NewRequest) | NewRequest returns the NotifyChargingLimitRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit#RequestFields) | RequestFields holds the fields of a NotifyChargingLimitRequest message (section 1.33.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit#Response) | Response is the OCPP 2.0.1 NotifyChargingLimitResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit#NewResponse) | NewResponse returns the NotifyChargingLimitResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit#ResponseFields) | ResponseFields holds the fields of a NotifyChargingLimitResponse message (section 1.33.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifycharginglimit).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingLimitType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#ChargingLimitType
[types.ChargingScheduleType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#ChargingScheduleType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
