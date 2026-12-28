# publishfirmware

```go
import "github.com/evcorehq/ocpp201messages/publishfirmware"
```

Package publishfirmware implements the OCPP 2.0.1 PublishFirmware message (Part
2, Messages, section 1.41): PublishFirmwareRequest and PublishFirmwareResponse.

The request goes from the CSMS to the Local Controller. It makes a firmware file
available to the stations of a Local Controller.

PublishFirmwareRequest (section 1.41.1): "This contains the field definition of
the PublishFirmwareRequest PDU sent by the CSMS to the Local Controller."

PublishFirmwareResponse (section 1.41.2): "This contains the field definition of
the PublishFirmwareResponse PDU sent by the Local Controller to the CSMS in
response to a PublishFirmwareRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
const (
    requestIdNumber = 1
)

location, err := types.NewString512("example")
if err != nil {
    fmt.Println(err)

    return
}

checksum, err := types.NewIdentifierString32("example")
if err != nil {
    fmt.Println(err)

    return
}

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

request := publishfirmware.NewRequest(publishfirmware.RequestFields{
    Location:      location,
    Retries:       nil,
    Checksum:      checksum,
    RequestId:     requestId,
    RetryInterval: nil,
    CustomData:    nil,
})

fmt.Println("location:", request.Location())
fmt.Println("checksum:", request.Checksum())
fmt.Println("requestId:", request.RequestId())
```

Output:

```text
location: example
checksum: example
requestId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Location` | `types.String512` | Location is location, string\[0..512\], 1..1. Spec: "Required. This contains a string containing a URI pointing to a location from which to retrieve the firmware." |
| `Retries` | `*types.Integer` | Retries is retries, integer, 0..1. Spec: "Optional. This specifies how many times the Charging Station must retry to download the firmware before giving up. If this field is not present, it is left to Charging Station to decide how many times it wants to retry. If the value is 0, it means: no retries." |
| `Checksum` | `types.IdentifierString32` | Checksum is checksum, identifierString\[0..32\], 1..1. Spec: "Required. The MD5 checksum over the entire firmware file as a hexadecimal string of length 32." |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of the request." |
| `RetryInterval` | `*types.Integer` | RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The interval in seconds after which a retry may be attempted. If this field is not present, it is left to Charging Station to decide how long to wait between attempts." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Indicates whether the request was accepted." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware#Request) | Request is the OCPP 2.0.1 PublishFirmwareRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware#NewRequest) | NewRequest returns the PublishFirmwareRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware#RequestFields) | RequestFields holds the fields of a PublishFirmwareRequest message (section 1.41.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware#Response) | Response is the OCPP 2.0.1 PublishFirmwareResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware#NewResponse) | NewResponse returns the PublishFirmwareResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware#ResponseFields) | ResponseFields holds the fields of a PublishFirmwareResponse message (section 1.41.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/publishfirmware).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#StatusInfoType
