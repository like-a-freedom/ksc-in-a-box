package kscapi

func eventMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// ConEvents (5)
		MethodConEventsSubscribe:                 {replayUnsafe: true, rawDecode: true},
		MethodConEventsUnSubscribe:               {replayUnsafe: true, ackOnly: true},
		MethodConEventsRetrieve:                  {replayUnsafe: true, rawDecode: true},
		MethodConEventsIsServiceConsoleAvailable: {},
		MethodConEventsIsAnyServiceConsoleAvail:  {},

		// EventNotificationProperties (5)
		MethodEventNotifGetDefaultSettings:    {},
		MethodEventNotifSetDefaultSettings:    {replayUnsafe: true, ackOnly: true},
		MethodEventNotifTestNotification:      {replayUnsafe: true, ackOnly: true},
		MethodEventNotifGetNotificationLimits: {},
		MethodEventNotifSetNotificationLimits: {replayUnsafe: true, ackOnly: true},

		// EventProcessing (5)
		MethodEventProcGetRecordCount:  {},
		MethodEventProcGetRecordRange:  {rawDecode: true},
		MethodEventProcInitiateDelete:  {replayUnsafe: true, ackOnly: true},
		MethodEventProcCancelDelete:    {replayUnsafe: true, ackOnly: true},
		MethodEventProcReleaseIterator: {replayUnsafe: true, ackOnly: true},

		// EventProcessingFactory (4)
		MethodEventProcCreate:         {replayUnsafe: true, rawDecode: true},
		MethodEventProcCreate2:        {replayUnsafe: true, rawDecode: true},
		MethodEventProcCreateForHost:  {replayUnsafe: true, rawDecode: true},
		MethodEventProcCreateForHost2: {replayUnsafe: true, rawDecode: true},

		// KillChain (2)
		MethodKillChainGetByIDs:  {rawDecode: true},
		MethodKillChainGetByIDs2: {rawDecode: true},

		// SiemExport (3)
		MethodSiemExportSetSettings:  {replayUnsafe: true, ackOnly: true},
		MethodSiemExportGetSettings:  {},
		MethodSiemExportTestSettings: {replayUnsafe: true, ackOnly: true},

		// SmsSenders (2)
		MethodSmsSendersAllow:      {replayUnsafe: true, ackOnly: true},
		MethodSmsSendersHasAllowed: {},

		// SpamEvents (4)
		MethodSpamEventsGetList:         {},
		MethodSpamEventsRemove:          {replayUnsafe: true, ackOnly: true},
		MethodSpamEventsAddExclusion:    {replayUnsafe: true, ackOnly: true},
		MethodSpamEventsRemoveExclusion: {replayUnsafe: true, ackOnly: true},

		// HostGroup incidents (4)
		MethodHostGroupFindIncidents:  {replayUnsafe: true, rawDecode: true},
		MethodHostGroupAddIncident:    {replayUnsafe: true},
		MethodHostGroupUpdateIncident: {replayUnsafe: true, ackOnly: true},
		MethodHostGroupDeleteIncident: {replayUnsafe: true, ackOnly: true},

		// QueriesStorage (8)
		MethodQueriesGetIds:  {},
		MethodQueriesGetList: {},
		MethodQueriesGet:     {},
		MethodQueriesAdd:     {replayUnsafe: true},
		MethodQueriesUpdate:  {replayUnsafe: true, ackOnly: true},
		MethodQueriesDelete:  {replayUnsafe: true, ackOnly: true},
		MethodQueriesExport:  {},
		MethodQueriesImport:  {replayUnsafe: true},

		// ReportManager (25)
		MethodReportEnumTypes:           {},
		MethodReportGetTypeDetailedInfo: {},
		MethodReportEnumReports:         {},
		MethodReportGetInfo:             {},
		MethodReportGetDefaultInfo:      {},
		MethodReportAdd:                 {replayUnsafe: true},
		MethodReportUpdate:              {replayUnsafe: true, ackOnly: true},
		MethodReportRemove:              {replayUnsafe: true, ackOnly: true},
		MethodReportExecuteAsync:        {replayUnsafe: true, rawDecode: true},
		MethodReportExecuteAsyncGetData: {replayUnsafe: true, rawDecode: true},
		MethodReportExecuteAsyncCancel:  {replayUnsafe: true, ackOnly: true},
		MethodReportCreateChartPNG:      {rawDecode: true},
		MethodReportGetIds:              {},
		MethodReportGetCommonData:       {},
		MethodReportGetConstantOutput:   {},
		MethodReportRequestStats:        {replayUnsafe: true, rawDecode: true},
		MethodReportCancelStatsRequest:  {replayUnsafe: true, ackOnly: true},
		MethodReportGetStatsData:        {replayUnsafe: true, rawDecode: true},
		MethodReportCollectStatsAsync:   {replayUnsafe: true, rawDecode: true},
		MethodReportCollectStatsCancel:  {replayUnsafe: true, ackOnly: true},
		MethodReportCollectStatsGetData: {replayUnsafe: true, rawDecode: true},
		MethodReportGetFilterSettings:   {},
		MethodReportCancelWaitSlaves:    {replayUnsafe: true, ackOnly: true},
		MethodReportResetStatsData:      {replayUnsafe: true, ackOnly: true},
		MethodReportGetAvailableDash:    {},
	}
}
