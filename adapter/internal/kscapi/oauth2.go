package kscapi

const (
	MethodOAuth2GetClients                    = "/api/v1.0/OAuth2.GetClients"
	MethodOAuth2UpdateClients                 = "/api/v1.0/OAuth2.UpdateClients"
	MethodOAuth2DeleteClients                 = "/api/v1.0/OAuth2.DeleteClients"
	MethodOAuth2GetNewClients                 = "/api/v1.0/OAuth2.GetNewClients"
	MethodOAuth2ApproveNewClients             = "/api/v1.0/OAuth2.ApproveNewClients"
	MethodOAuth2DeclineNewClients             = "/api/v1.0/OAuth2.DeclineNewClients"
	MethodOAuth2GetClientsToRegistration      = "/api/v1.0/OAuth2.GetClientsToRegistration"
	MethodOAuth2ConfirmClientsRegistration    = "/api/v1.0/OAuth2.ConfirmClientsRegistration"
	MethodOAuth2DeclineClientsRegistration    = "/api/v1.0/OAuth2.DeclineClientsRegistration"
	MethodOAuth2GetResServers                 = "/api/v1.0/OAuth2.GetResServers"
	MethodOAuth2UpdateResServers              = "/api/v1.0/OAuth2.UpdateResServers"
	MethodOAuth2DeleteResServers              = "/api/v1.0/OAuth2.DeleteResServers"
	MethodOAuth2GetNewResServers              = "/api/v1.0/OAuth2.GetNewResServers"
	MethodOAuth2ApproveNewResServers          = "/api/v1.0/OAuth2.ApproveNewResServers"
	MethodOAuth2DeclineNewResServers          = "/api/v1.0/OAuth2.DeclineNewResServers"
	MethodOAuth2GetResServersToRegistration   = "/api/v1.0/OAuth2.GetResServersToRegistration"
	MethodOAuth2ConfirmResServersRegistration = "/api/v1.0/OAuth2.ConfirmResServersRegistration"
	MethodOAuth2DeclineResServersRegistration = "/api/v1.0/OAuth2.DeclineResServersRegistration"
)

func BuildOAuth2FilterByState(state int) map[string]any {
	return map[string]any{"nFilterByState": state}
}
