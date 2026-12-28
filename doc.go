// Package ocpp201messages implements the messages of OCPP 2.0.1 Edition 4,
// Part 2 (Specification), section 1 Messages, with the errata sheet
// 2026-09, and the rules that the spec states for their fields.
//
// This root package holds only the overview. Each message has a package of
// its own, named after the message in lower case, such as authorize or
// transactionevent. The module holds all 64 messages, checked against the
// official JSON schemas of Part 3, with fuzz, race and benchmark suites.
// v1.0.0 is the first stable release.
//
// # Scope
//
// The module holds only the messages of Part 2, section 1. The primitive
// datatypes, datatypes and enumerations, and their rules, belong to
// [github.com/evcorehq/ocpp201types]. The use cases of Part 2 describe
// behaviour and are not checked here. JSON encoding (Part 4, OCPP-J)
// belongs to the transport library, github.com/evcorehq/ocpp201j.
//
// # Messages
//
// Each message package has a Request and a Response type. Build them with
// NewRequest(RequestFields) and NewResponse(ResponseFields), which take the
// validated values of ocpp201types. A message is immutable: its fields are
// unexported, and each field has an accessor with the spec name. An
// optional field is a pointer, and nil means that the message does not
// have the field.
//
// Every message has the optional customData field of the JSON schemas,
// of type CustomDataType from ocpp201types.
//
// # Errors
//
// A constructor returns an error only when section 1 states a rule for
// the message, or when a class field holds a value that its ocpp201types
// constructor did not build. The error joins one *ValidationError of
// ocpp201types for each broken rule. Its Field is the path of the field in
// the message, such as "idTokenInfo.status". The package never panics,
// logs or exits.
//
// # Messages from the Charging Station
//
//   - [github.com/evcorehq/ocpp201messages/authorize] asks whether an
//     identifier may charge.
//   - [github.com/evcorehq/ocpp201messages/bootnotification] announces the
//     station after a start, and asks to be accepted.
//   - [github.com/evcorehq/ocpp201messages/clearedcharginglimit] reports that
//     an external charging limit no longer applies.
//   - [github.com/evcorehq/ocpp201messages/firmwarestatusnotification] reports
//     the progress of a firmware update.
//   - [github.com/evcorehq/ocpp201messages/get15118evcertificate] asks for an
//     ISO 15118 contract certificate for the vehicle.
//   - [github.com/evcorehq/ocpp201messages/getcertificatestatus] asks for the
//     OCSP revocation status of a certificate.
//   - [github.com/evcorehq/ocpp201messages/heartbeat] shows that the station
//     is alive, and asks for the current time.
//   - [github.com/evcorehq/ocpp201messages/logstatusnotification] reports the
//     progress of a log upload.
//   - [github.com/evcorehq/ocpp201messages/metervalues] sends meter samples
//     outside a transaction.
//   - [github.com/evcorehq/ocpp201messages/notifycharginglimit] reports a
//     charging limit set by an external system.
//   - [github.com/evcorehq/ocpp201messages/notifycustomerinformation] sends
//     the data that CustomerInformation asked for.
//   - [github.com/evcorehq/ocpp201messages/notifydisplaymessages] sends the
//     messages that GetDisplayMessages asked for.
//   - [github.com/evcorehq/ocpp201messages/notifyevchargingneeds] passes on
//     the energy that the vehicle needs.
//   - [github.com/evcorehq/ocpp201messages/notifyevchargingschedule] passes on
//     the charging schedule that the vehicle plans.
//   - [github.com/evcorehq/ocpp201messages/notifyevent] reports events of the
//     device model and its monitors.
//   - [github.com/evcorehq/ocpp201messages/notifymonitoringreport] sends the
//     monitors that GetMonitoringReport asked for.
//   - [github.com/evcorehq/ocpp201messages/notifyreport] sends the variables
//     that a report asked for.
//   - [github.com/evcorehq/ocpp201messages/publishfirmwarestatusnotification]
//     reports the progress of PublishFirmware.
//   - [github.com/evcorehq/ocpp201messages/reportchargingprofiles] sends the
//     charging profiles that GetChargingProfiles asked for.
//   - [github.com/evcorehq/ocpp201messages/reservationstatusupdate] reports
//     that a reservation expired or was removed.
//   - [github.com/evcorehq/ocpp201messages/securityeventnotification] reports
//     a security event.
//   - [github.com/evcorehq/ocpp201messages/signcertificate] asks for a
//     signature on a certificate signing request.
//   - [github.com/evcorehq/ocpp201messages/statusnotification] reports the
//     status of a connector.
//   - [github.com/evcorehq/ocpp201messages/transactionevent] reports the
//     start, an update or the end of a transaction.
//
// # Messages from the CSMS
//
//   - [github.com/evcorehq/ocpp201messages/cancelreservation] cancels a
//     reservation.
//   - [github.com/evcorehq/ocpp201messages/certificatesigned] delivers the
//     certificate that the station asked for with SignCertificate.
//   - [github.com/evcorehq/ocpp201messages/changeavailability] takes the
//     station, an EVSE or a connector in or out of service.
//   - [github.com/evcorehq/ocpp201messages/clearcache] empties the
//     Authorization Cache.
//   - [github.com/evcorehq/ocpp201messages/clearchargingprofile] removes
//     charging profiles.
//   - [github.com/evcorehq/ocpp201messages/cleardisplaymessage] removes a
//     message from the display.
//   - [github.com/evcorehq/ocpp201messages/clearvariablemonitoring] removes
//     monitors from variables.
//   - [github.com/evcorehq/ocpp201messages/costupdated] gives the running cost
//     of a transaction.
//   - [github.com/evcorehq/ocpp201messages/customerinformation] asks for the
//     data the station holds about a customer, or clears it.
//   - [github.com/evcorehq/ocpp201messages/deletecertificate] deletes a
//     certificate from the station.
//   - [github.com/evcorehq/ocpp201messages/getbasereport] asks for a
//     predefined report of the device model.
//   - [github.com/evcorehq/ocpp201messages/getchargingprofiles] asks for the
//     charging profiles that the station holds.
//   - [github.com/evcorehq/ocpp201messages/getcompositeschedule] asks for the
//     schedule that results from all charging profiles.
//   - [github.com/evcorehq/ocpp201messages/getdisplaymessages] asks for the
//     messages that the station can display.
//   - [github.com/evcorehq/ocpp201messages/getinstalledcertificateids] lists
//     the certificates installed in the station.
//   - [github.com/evcorehq/ocpp201messages/getlocallistversion] asks for the
//     version of the Local Authorization List.
//   - [github.com/evcorehq/ocpp201messages/getlog] asks the station to upload
//     a log file.
//   - [github.com/evcorehq/ocpp201messages/getmonitoringreport] asks for the
//     monitors that are set.
//   - [github.com/evcorehq/ocpp201messages/getreport] asks for the variables
//     of selected components.
//   - [github.com/evcorehq/ocpp201messages/gettransactionstatus] asks whether
//     messages of a transaction are still in the queue.
//   - [github.com/evcorehq/ocpp201messages/getvariables] reads variables of
//     the device model.
//   - [github.com/evcorehq/ocpp201messages/installcertificate] installs a root
//     certificate.
//   - [github.com/evcorehq/ocpp201messages/publishfirmware] makes a firmware
//     file available to the stations of a Local Controller.
//   - [github.com/evcorehq/ocpp201messages/requeststarttransaction] asks the
//     station to start a transaction.
//   - [github.com/evcorehq/ocpp201messages/requeststoptransaction] asks the
//     station to stop a transaction.
//   - [github.com/evcorehq/ocpp201messages/reservenow] reserves an EVSE for an
//     identifier.
//   - [github.com/evcorehq/ocpp201messages/reset] restarts the station or one
//     EVSE.
//   - [github.com/evcorehq/ocpp201messages/sendlocallist] sends the Local
//     Authorization List, whole or as changes.
//   - [github.com/evcorehq/ocpp201messages/setchargingprofile] sets a charging
//     profile on an EVSE.
//   - [github.com/evcorehq/ocpp201messages/setdisplaymessage] sets a message
//     for the display.
//   - [github.com/evcorehq/ocpp201messages/setmonitoringbase] activates a
//     predefined set of monitors.
//   - [github.com/evcorehq/ocpp201messages/setmonitoringlevel] sets the
//     severity from which the station reports events.
//   - [github.com/evcorehq/ocpp201messages/setnetworkprofile] stores a network
//     connection profile.
//   - [github.com/evcorehq/ocpp201messages/setvariablemonitoring] sets
//     monitors on variables.
//   - [github.com/evcorehq/ocpp201messages/setvariables] writes variables of
//     the device model.
//   - [github.com/evcorehq/ocpp201messages/triggermessage] asks the station to
//     send a message now.
//   - [github.com/evcorehq/ocpp201messages/unlockconnector] unlocks a
//     connector.
//   - [github.com/evcorehq/ocpp201messages/unpublishfirmware] stops the offer
//     of a published firmware file.
//   - [github.com/evcorehq/ocpp201messages/updatefirmware] asks the station to
//     download and install firmware.
//
// # Messages from either side
//
//   - [github.com/evcorehq/ocpp201messages/datatransfer] carries data that
//     OCPP does not define, for one vendor.
package ocpp201messages
