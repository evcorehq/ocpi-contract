// Package ocpicontract holds the contract between the EVCore OCPI engine and
// its modules: the OpenAPI document, the header names, the configuration
// format and the conformance kit.
//
// The gateway names the calling party in the Evcore- headers of each request
// that it forwards. It clears the ones that came from outside with
// [RemoveEngineHeaders] and adds its own with [PartyHeaders.Write]. A module
// reads them with [ParsePartyHeaders].
//
// The gateway and the core find the modules in a configuration of one line
// per module interface, which [ParseConfig] reads.
//
// The other parts of the contract come with milestone M1. The plan is in
// docs/plans.
package ocpicontract
