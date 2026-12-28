# triggermessage

```go
import "github.com/evcorehq/ocpp201messages/triggermessage"
```

Package triggermessage implements the OCPP 2.0.1 TriggerMessage message (Part 2,
Messages, section 1.61): TriggerMessageRequest and TriggerMessageResponse.

The request goes from the CSMS to the Charging Station. It asks the station to
send a message now.

TriggerMessageRequest (section 1.61.1): "This contains the field definition of
the TriggerMessageRequest PDU sent by the CSMS to the Charging Station."

TriggerMessageResponse (section 1.61.2): "This contains the field definition of
the TriggerMessageResponse PDU sent by the Charging Station to the CSMS in
response to TriggerMessageResponse."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
requestedMessage := types.MessageTriggerEnumTypeBootNotification

request, err := triggermessage.NewRequest(triggermessage.RequestFields{
    RequestedMessage: requestedMessage,
    Evse:             nil,
    CustomData:       nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestedMessage:", request.RequestedMessage())
```

Output:

```text
requestedMessage: BootNotification
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestedMessage` | `types.MessageTriggerEnumType` | RequestedMessage is requestedMessage, [types.MessageTriggerEnumType], 1..1. Spec: "Required. Type of message to be triggered." |
| `Evse` | `*types.EVSEType` | Evse is evse, [types.EVSEType], 0..1. Spec: "Optional. Can be used to specifiy the EVSE and Connector if required for the message which needs to be sent." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.TriggerMessageStatusEnumType` | Status is status, [types.TriggerMessageStatusEnumType], 1..1. Spec: "Required. Indicates whether the Charging Station will send the requested notification or not." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage#Request) | Request is the OCPP 2.0.1 TriggerMessageRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage#NewRequest) | NewRequest returns the TriggerMessageRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage#RequestFields) | RequestFields holds the fields of a TriggerMessageRequest message (section 1.61.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage#Response) | Response is the OCPP 2.0.1 TriggerMessageResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage#NewResponse) | NewResponse returns the TriggerMessageResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage#ResponseFields) | ResponseFields holds the fields of a TriggerMessageResponse message (section 1.61.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/triggermessage).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
[types.EVSEType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#EVSEType
[types.MessageTriggerEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#MessageTriggerEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#StatusInfoType
[types.TriggerMessageStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#TriggerMessageStatusEnumType
