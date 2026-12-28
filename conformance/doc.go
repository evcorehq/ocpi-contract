// Package conformance checks a module against the contract of the EVCore OCPI
// engine. It sends real HTTP requests to the base URL of the module, and
// knows nothing about how the module is built.
//
// [Run] does every check and returns one [Result] for each, in a fixed order:
//
//	registration    the configuration line of the module is correct
//	reachable       the module answers a request
//	envelope        the answer has the OCPI response format
//	message-ids     the answer repeats the message IDs of the request
//	party-headers   a request without a party header gets HTTP 400
//
// The Source of a Result names the section of the contract or of the OCPI spec
// that asks for it.
//
// # In a test and in CI
//
// A module in Go calls Run in a test of its own, against an httptest server.
// A module in any other language uses the command ocpi-conformance, which runs
// the same checks against every module of a configuration file.
package conformance
