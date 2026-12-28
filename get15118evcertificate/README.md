# get15118evcertificate

```go
import "github.com/evcorehq/ocpp201messages/get15118evcertificate"
```

Package get15118evcertificate implements the OCPP 2.0.1 Get15118EVCertificate
message (Part 2, Messages, section 1.16): Get15118EVCertificateRequest and
Get15118EVCertificateResponse.

The request goes from the Charging Station to the CSMS. It asks for an ISO 15118
contract certificate for the vehicle.

Get15118EVCertificateRequest (section 1.16.1): "This message is sent by the
Charging Station to the CSMS if an ISO 15118 vehicle selects the service
Certificate installation. NOTE: This message is based on
CertificateInstallationReq Res from ISO 15118 2."

Get15118EVCertificateResponse (section 1.16.2): "Response message from CSMS to
Charging Station containing the status and optionally new certificate. NOTE:
This message is based on CertificateInstallationReq Res from ISO 15118-2."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp201types.

```go
iso15118SchemaVersion, err := types.NewString50("example")
if err != nil {
    fmt.Println(err)

    return
}

exiRequest, err := types.NewString5600("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := get15118evcertificate.NewRequest(
    get15118evcertificate.RequestFields{
        Iso15118SchemaVersion: iso15118SchemaVersion,
        Action:                types.CertificateActionEnumTypeInstall,
        ExiRequest:            exiRequest,
        CustomData:            nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("iso15118SchemaVersion:", request.Iso15118SchemaVersion())
fmt.Println("action:", request.Action())
fmt.Println("exiRequest:", request.ExiRequest())
```

Output:

```text
iso15118SchemaVersion: example
action: Install
exiRequest: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Iso15118SchemaVersion` | `types.String50` | Iso15118SchemaVersion is iso15118SchemaVersion, string\[0..50\], 1..1. Spec: "Required. Schema version currently used for the 15118 session between EV and Charging Station. Needed for parsing of the EXI stream by the CSMS." |
| `Action` | `types.CertificateActionEnumType` | Action is action, [types.CertificateActionEnumType], 1..1. Spec: "Required. Defines whether certificate needs to be installed or updated." |
| `ExiRequest` | `types.String5600` | ExiRequest is exiRequest, string\[0..5600\], 1..1. Spec: "Required. Raw CertificateInstallationReq request from EV, Base64 encoded." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.Iso15118EVCertificateStatusEnumType` | Status is status, [types.Iso15118EVCertificateStatusEnumType], 1..1. Spec: "Required. Indicates whether the message was processed properly." |
| `ExiResponse` | `types.String5600` | ExiResponse is exiResponse, string\[0..5600\], 1..1. Spec: "Required. Raw CertificateInstallationRes response for the EV, Base64 encoded. The Charging Station can let the CSMS know it supports a higher field size by reporting this using the device model as OCPPCommCtrlr.FieldLength\['Get15118EVCertificateRes ponse.exiResponse'\] = \<New max length>" |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate#Request) | Request is the OCPP 2.0.1 Get15118EVCertificateRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate#NewRequest) | NewRequest returns the Get15118EVCertificateRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate#RequestFields) | RequestFields holds the fields of a Get15118EVCertificateRequest message (section 1.16.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate#Response) | Response is the OCPP 2.0.1 Get15118EVCertificateResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate#NewResponse) | NewResponse returns the Get15118EVCertificateResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate#ResponseFields) | ResponseFields holds the fields of a Get15118EVCertificateResponse message (section 1.16.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201messages/get15118evcertificate).
This package is part of [`ocpp201messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateActionEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CertificateActionEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#CustomDataType
[types.Iso15118EVCertificateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#Iso15118EVCertificateStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp201types#StatusInfoType
