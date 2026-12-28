//go:build !functional && !integration

package ocpp201messages_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/authorize"
	types "github.com/evcorehq/ocpp201types"
)

// Example builds an AuthorizeRequest, and shows the error of a message that
// breaks a rule. Every message package works in this way: build each field
// with its constructor in ocpp201types, then the message.
func Example() {
	identifier, err := types.NewIdentifierString36("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        identifier,
		Type:           types.IdTokenEnumTypeISO14443,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := authorize.NewRequest(authorize.RequestFields{
		Certificate:                 nil,
		IdToken:                     idToken,
		Iso15118CertificateHashData: nil,
		CustomData:                  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(request.IdToken().Type(), request.IdToken().IdToken())

	// A response without its required idTokenInfo. The error names each
	// field that breaks a rule, and the section that states the rule.
	_, err = authorize.NewResponse(authorize.ResponseFields{
		CertificateStatus: nil,
		IdTokenInfo:       types.IdTokenInfoType{},
		CustomData:        nil,
	})
	fmt.Println(err)
	// Output:
	// ISO14443 04A1B2C3
	// idTokenInfo.status: value cannot be empty: current status of the ID Token (AuthorizationStatusEnumType, OCPP 2.0.1 Part 2 Datatypes 2.27)
}
