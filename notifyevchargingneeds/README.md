# notifyevchargingneeds

```go
import "github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
```

Package notifyevchargingneeds implements the OCPP 2.0.1 NotifyEVChargingNeeds
message (Part 2, Messages, section 1.36): NotifyEVChargingNeedsRequest and
NotifyEVChargingNeedsResponse.

The request goes from the Charging Station to the CSMS. It passes on the energy
that the vehicle needs.

NotifyEVChargingNeedsRequest (section 1.36.1): "The Charging Station uses this
message to communicate the charging needs as calculated by the EV to the CSMS."

NotifyEVChargingNeedsResponse (section 1.36.2): "Response to a
NotifyEVChargingNeedsRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
const (
    evseIdNumber = 1
)

evseId, err := types.NewInteger(evseIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

chargingNeeds, err := types.NewChargingNeedsType(
    types.ChargingNeedsTypeFields{
        RequestedEnergyTransfer: types.EnergyTransferModeEnumTypeDC,
        DepartureTime:           nil,
        AcChargingParameters:    nil,
        DcChargingParameters:    nil,
        CustomData:              nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifyevchargingneeds.NewRequest(
    notifyevchargingneeds.RequestFields{
        MaxScheduleTuples: nil,
        EvseId:            evseId,
        ChargingNeeds:     chargingNeeds,
        CustomData:        nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("evseId:", request.EvseId())
fmt.Println("chargingNeeds:", request.ChargingNeeds())
```

Output:

```text
evseId: 1
chargingNeeds: ChargingNeedsType{requestedEnergyTransfer: DC}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `MaxScheduleTuples` | `*types.Integer` | MaxScheduleTuples is maxScheduleTuples, integer, 0..1. Spec: "Optional. Contains the maximum schedule tuples the car supports per schedule." |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 1..1. Spec: "Required. Defines the EVSE and connector to which the EV is connected. EvseId may not be 0." |
| `ChargingNeeds` | `types.ChargingNeedsType` | ChargingNeeds is chargingNeeds, [types.ChargingNeedsType], 1..1. Spec: "Required. The characteristics of the energy delivery required." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.NotifyEVChargingNeedsStatusEnumType` | Status is status, [types.NotifyEVChargingNeedsStatusEnumType], 1..1. Spec: "Required. Returns whether the CSMS has been able to process the message successfully. It does not imply that the evChargingNeeds can be met with the current charging profile." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds#Request) | Request is the OCPP 2.0.1 NotifyEVChargingNeedsRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds#NewRequest) | NewRequest returns the NotifyEVChargingNeedsRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds#RequestFields) | RequestFields holds the fields of a NotifyEVChargingNeedsRequest message (section 1.36.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds#Response) | Response is the OCPP 2.0.1 NotifyEVChargingNeedsResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds#NewResponse) | NewResponse returns the NotifyEVChargingNeedsResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds#ResponseFields) | ResponseFields holds the fields of a NotifyEVChargingNeedsResponse message (section 1.36.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/notifyevchargingneeds).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingNeedsType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#ChargingNeedsType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
[types.NotifyEVChargingNeedsStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#NotifyEVChargingNeedsStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#StatusInfoType
