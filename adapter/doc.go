// Package kscapiadapter reads group roots and their direct device members
// from a standalone KSC Linux Administration Server.
//
// Create one client per target and authorization context with NewClient.
// The caller owns Client.Close. A search may return usable rows alongside
// an error. Check both the error and DevicePage.Coverage before interpreting
// absent devices. References identify records and convey no permissions.
package kscapiadapter
