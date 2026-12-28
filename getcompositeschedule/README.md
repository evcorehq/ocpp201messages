# getcompositeschedule

```go
import "github.com/evcorehq/ocpp201messages/getcompositeschedule"
```

Package getcompositeschedule implements the OCPP 2.0.1 GetCompositeSchedule
message (Part 2, Messages, section 1.20): GetCompositeScheduleRequest and
GetCompositeScheduleResponse.

The request goes from the CSMS to the Charging Station. It asks for the schedule
that results from all charging profiles.

GetCompositeScheduleRequest (section 1.20.1): "This contains the field
definition of the GetCompositeScheduleRequest PDU sent by the CSMS to the
Charging Station."

GetCompositeScheduleResponse (section 1.20.2): "This contains the field
definition of the GetCompositeScheduleResponse PDU sent by the Charging Station
to the CSMS in response to a GetCompositeScheduleRequest ."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
const (
    durationNumber = 1
    evseIdNumber   = 1
)

duration, err := types.NewInteger(durationNumber)
if err != nil {
    fmt.Println(err)

    return
}

evseId, err := types.NewInteger(evseIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := getcompositeschedule.NewRequest(
    getcompositeschedule.RequestFields{
        Duration:         duration,
        ChargingRateUnit: nil,
        EvseId:           evseId,
        CustomData:       nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("duration:", request.Duration())
fmt.Println("evseId:", request.EvseId())
```

Output:

```text
duration: 1
evseId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Duration` | `types.Integer` | Duration is duration, integer, 1..1. Spec: "Required. Length of the requested schedule in seconds." |
| `ChargingRateUnit` | `*types.ChargingRateUnitEnumType` | ChargingRateUnit is chargingRateUnit, [types.ChargingRateUnitEnumType], 0..1. Spec: "Optional. Can be used to force a power or current profile." |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 1..1. Spec: "Required. The ID of the EVSE for which the schedule is requested. When evseid=0, the Charging Station will calculate the expected consumption for the grid connection." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. The Charging Station will indicate if it was able to process the request" |
| `Schedule` | `*types.CompositeScheduleType` | Schedule is schedule, [types.CompositeScheduleType], 0..1. Spec: "Optional. This field contains the calculated composite schedule. It may only be omitted when this message contains status Rejected." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule#Request) | Request is the OCPP 2.0.1 GetCompositeScheduleRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule#NewRequest) | NewRequest returns the GetCompositeScheduleRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule#RequestFields) | RequestFields holds the fields of a GetCompositeScheduleRequest message (section 1.20.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule#Response) | Response is the OCPP 2.0.1 GetCompositeScheduleResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule#NewResponse) | NewResponse returns the GetCompositeScheduleResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule#ResponseFields) | ResponseFields holds the fields of a GetCompositeScheduleResponse message (section 1.20.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/getcompositeschedule).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingRateUnitEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#ChargingRateUnitEnumType
[types.CompositeScheduleType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CompositeScheduleType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#StatusInfoType
