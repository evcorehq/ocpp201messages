# clearedcharginglimit

```go
import "github.com/evcorehq/ocpp201messages/clearedcharginglimit"
```

Package clearedcharginglimit implements the OCPP 2.0.1 ClearedChargingLimit
message (Part 2, Messages, section 1.9): ClearedChargingLimitRequest and
ClearedChargingLimitResponse.

The request goes from the Charging Station to the CSMS. It reports that an
external charging limit no longer applies.

ClearedChargingLimitRequest (section 1.9.1): "This contains the field definition
of the ClearedChargingLimitRequest PDU sent by the Charging Station to the
CSMS."

ClearedChargingLimitResponse (section 1.9.2): "This contains the field
definition of the ClearedChargingLimitResponse PDU sent by the CSMS to the
Charging Station. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
request, err := clearedcharginglimit.NewRequest(
    clearedcharginglimit.RequestFields{
        ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
        EvseId:              nil,
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("chargingLimitSource:", request.ChargingLimitSource())
```

Output:

```text
chargingLimitSource: EMS
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ChargingLimitSource` | `types.ChargingLimitSourceEnumType` | ChargingLimitSource is chargingLimitSource, [types.ChargingLimitSourceEnumType], 1..1. Spec: "Required. Source of the charging limit." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0..1. Spec: "Optional. EVSE Identifier." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit#Request) | Request is the OCPP 2.0.1 ClearedChargingLimitRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit#NewRequest) | NewRequest returns the ClearedChargingLimitRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit#RequestFields) | RequestFields holds the fields of a ClearedChargingLimitRequest message (section 1.9.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit#Response) | Response is the OCPP 2.0.1 ClearedChargingLimitResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit#NewResponse) | NewResponse returns the ClearedChargingLimitResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit#ResponseFields) | ResponseFields holds the fields of a ClearedChargingLimitResponse message (section 1.9.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/clearedcharginglimit).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingLimitSourceEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#ChargingLimitSourceEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
