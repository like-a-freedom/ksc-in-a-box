// Command ksc-api-adapter is the standalone binary that loads configuration and
// secrets, binds operator policy, constructs the client and HTTPS server, and
// coordinates shutdown. It also exposes the `init`, `healthcheck` and `serve`
// subcommands.
package main
