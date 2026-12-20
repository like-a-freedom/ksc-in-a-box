// Package kscapi is the anti-corruption layer over Kaspersky Security Center
// Linux 17 OpenAPI v1.0. It owns native requests, filter encoding, TLS,
// sessions, KSC envelopes, chunk traversal and accessor release.
//
// Policy, REST types and coverage decisions stay outside this package.
// Its only local dependencies are endpoint validation and request telemetry.
package kscapi
