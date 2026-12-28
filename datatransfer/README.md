# datatransfer

```go
import "github.com/evcorehq/ocpp201messages/datatransfer"
```

Package datatransfer implements the OCPP 2.0.1 DataTransfer message (Part 2,
Messages, section 1.13): DataTransferRequest and DataTransferResponse.

Either side sends the request. It carries data that OCPP does not define, for
one vendor.

DataTransferRequest (section 1.13.1): "This contains the field definition of the
DataTransferRequest PDU sent either by the CSMS to the Charging Station or vice
versa."

DataTransferResponse (section 1.13.2): "This contains the field definition of
the DataTransferResponse PDU sent by the Charging Station to the CSMS or vice
versa in response to a DataTransferRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
vendorId, err := types.NewString255("com.example")
if err != nil {
    fmt.Println(err)

    return
}

request := datatransfer.NewRequest(datatransfer.RequestFields{
    MessageId:  nil,
    Data:       nil,
    VendorId:   vendorId,
    CustomData: nil,
})

fmt.Println("vendorId:", request.VendorId())
```

Output:

```text
vendorId: com.example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `MessageId` | `*types.String50` | MessageId is messageId, string\[0..50\], 0..1. Spec: "Optional. May be used to indicate a specific message or implementation." |
| `Data` | `json.RawMessage` | Data is data, anyType, 0..1. Spec: "Optional. Data without specified length or format. This needs to be decided by both parties (Open to implementation)." Any JSON value, as raw JSON text. nil means that the field is absent. The package does not read it. |
| `VendorId` | `types.String255` | VendorId is vendorId, string\[0..255\], 1..1. Spec: "Required. This identifies the Vendor specific implementation" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DataTransferStatusEnumType` | Status is status, [types.DataTransferStatusEnumType], 1..1. Spec: "Required. This indicates the success or failure of the data transfer." |
| `Data` | `json.RawMessage` | Data is data, anyType, 0..1. Spec: "Optional. Data without specified length or format, in response to request." Any JSON value, as raw JSON text. nil means that the field is absent. The package does not read it. |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer#Request) | Request is the OCPP 2.0.1 DataTransferRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer#NewRequest) | NewRequest returns the DataTransferRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer#RequestFields) | RequestFields holds the fields of a DataTransferRequest message (section 1.13.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer#Response) | Response is the OCPP 2.0.1 DataTransferResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer#NewResponse) | NewResponse returns the DataTransferResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer#ResponseFields) | ResponseFields holds the fields of a DataTransferResponse message (section 1.13.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/datatransfer).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
[types.DataTransferStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#DataTransferStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#StatusInfoType
