package kscapi

// KSC OpenAPI v1.0 routes every native method at /api/v1.0/<Class>.<Method>.
// The constants below are the only place these paths live.
const (
	MethodStartSession      = "/api/v1.0/Session.StartSession"
	MethodEndSession        = "/api/v1.0/Session.EndSession"
	MethodGroupIdGroups     = "/api/v1.0/HostGroup.GroupIdGroups"
	MethodGroupIdUnassigned = "/api/v1.0/HostGroup.GroupIdUnassigned"
	MethodGetGroupInfoEx    = "/api/v1.0/HostGroup.GetGroupInfoEx"
	MethodGetHostInfo       = "/api/v1.0/HostGroup.GetHostInfo"
	MethodFindHosts         = "/api/v1.0/HostGroup.FindHosts"
	MethodGetItemsChunk     = "/api/v1.0/ChunkAccessor.GetItemsChunk"
	MethodChunkRelease      = "/api/v1.0/ChunkAccessor.Release"
)

// Host and group attribute names as they appear inside a KSC envelope.
const (
	AttrHostName    = "KLHST_WKS_HOSTNAME"
	AttrStatusID    = "KLHST_WKS_STATUS_ID"
	AttrLastVisible = "KLHST_WKS_LAST_VISIBLE"
	AttrFQDN        = "KLHST_WKS_FQDN"
	AttrDisplayName = "KLHST_WKS_DN"
	AttrGroupName   = "name"
	AttrGroupID     = "KLHST_WKS_GROUPID"

	AttrInstanceID = "KLHST_INSTANCEID"
	AttrVServerID  = "KLVSRV_ID"

	ParamCurVSOnly = "KLGRP_FIND_FROM_CUR_VS_ONLY"
	ParamRowsLimit = "KLGRP_HST_ROWS_COUNT_LIMIT"
)
