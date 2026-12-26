package kscapi

// KSC OpenAPI v1.0 routes every native method at /api/v1.0/<Class>.<Method>.
// The constants below are the only place these paths live.
const (
	MethodStartSession      = "/api/v1.0/Session.StartSession"
	MethodEndSession        = "/api/v1.0/Session.EndSession"
	MethodGroupIdGroups     = "/api/v1.0/HostGroup.GroupIdGroups"
	MethodGroupIdUnassigned = "/api/v1.0/HostGroup.GroupIdUnassigned"
	MethodGetGroupInfoEx    = "/api/v1.0/HostGroup.GetGroupInfoEx"
	MethodFindGroups        = "/api/v1.0/HostGroup.FindGroups"
	MethodAddGroup          = "/api/v1.0/HostGroup.AddGroup"
	MethodUpdateGroup       = "/api/v1.0/HostGroup.UpdateGroup"
	MethodRemoveGroup       = "/api/v1.0/HostGroup.RemoveGroup"
	MethodGetHostInfo       = "/api/v1.0/HostGroup.GetHostInfo"
	MethodFindHosts         = "/api/v1.0/HostGroup.FindHosts"
	MethodMoveHostsToGroup  = "/api/v1.0/HostGroup.MoveHostsToGroup"
	MethodRemoveHosts       = "/api/v1.0/HostGroup.RemoveHosts"
	MethodUpdateHost        = "/api/v1.0/HostGroup.UpdateHost"
	MethodSendWolSignal     = "/api/v1.0/WolSender.SendWolSignal"
	MethodGetItemsChunk     = "/api/v1.0/ChunkAccessor.GetItemsChunk"
	MethodGetItemsCount     = "/api/v1.0/ChunkAccessor.GetItemsCount"
	MethodChunkRelease      = "/api/v1.0/ChunkAccessor.Release"

	MethodCheckActionState   = "/api/v1.0/AsyncActionStateChecker.CheckActionState"
	MethodSsRead             = "/api/v1.0/SsContents.Ss_Read"
	MethodSsUpdate           = "/api/v1.0/SsContents.Ss_Update"
	MethodSsReplace          = "/api/v1.0/SsContents.Ss_Replace"
	MethodSsDelete           = "/api/v1.0/SsContents.Ss_Delete"
	MethodSsApply            = "/api/v1.0/SsContents.Ss_Apply"
	MethodSsApplyAsync       = "/api/v1.0/SsContents.Ss_ApplyAsync"
	MethodSsRelease          = "/api/v1.0/SsContents.Ss_Release"
	MethodInitiateFileUpload = "/api/v1.0/FilesAcceptor.InitiateFileUpload"
	MethodCancelFileUpload   = "/api/v1.0/FilesAcceptor.CancelFileUpload"
)

// Host and group attribute names as they appear inside a KSC envelope.
const (
	AttrHostName      = "KLHST_WKS_HOSTNAME"
	AttrStatusID      = "KLHST_WKS_STATUS_ID"
	AttrLastVisible   = "KLHST_WKS_LAST_VISIBLE"
	AttrFQDN          = "KLHST_WKS_FQDN"
	AttrDisplayName   = "KLHST_WKS_DN"
	AttrGroupName     = "name"
	AttrGroupID       = "KLHST_WKS_GROUPID"
	AttrGroupParentID = "parentId"
	AttrGroupCreated  = "creationDate"
	AttrGroupUpdated  = "lastUpdate"
	AttrGroupChildGrp = "KLGRP_CHLDGRP_CNT"
	AttrGroupChildHst = "KLGRP_CHLDHST_CNT"
	ParamSlaveDepth   = "KLSRVH_SLAVE_REC_DEPTH"

	AttrInstanceID = "KLHST_INSTANCEID"
	AttrVServerID  = "KLVSRV_ID"

	ParamCurVSOnly = "KLGRP_FIND_FROM_CUR_VS_ONLY"
	ParamRowsLimit = "KLGRP_HST_ROWS_COUNT_LIMIT"

	AttrConcatArray    = "KLPRSS_ValConcatArray"
	AttrConcatItemName = "KLPRSS_ValConcatItemName"
	AttrObjRevision    = "KLEXTAUD_OBJ_REVISION"
)
