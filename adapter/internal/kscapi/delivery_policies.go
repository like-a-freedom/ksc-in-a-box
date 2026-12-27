package kscapi

// deliveryMethodPolicies returns transport allowlist policies for all 160 delivery
// Delivery methods, ready for registerMethodPolicies() in registry.go.
// 62 replay-safe reads, 98 replay-unsafe mutations/async/handle operations.
func deliveryMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// FileManager (6)
		MethodFileManagerSaveFile:          {replayUnsafe: true, ackOnly: true},
		MethodFileManagerSetFileAttributes: {replayUnsafe: true, ackOnly: true},
		MethodFileManagerDeleteFile:        {replayUnsafe: true, ackOnly: true},
		MethodFileManagerGetFiles:          {allowNull: true},
		MethodFileManagerGetFileData:       {},
		MethodFileManagerGetFileData2:      {},

		// FilesAcceptor (2)
		MethodFilesAcceptorInitiateFileUpload: {replayUnsafe: true, rawDecode: true},
		MethodFilesAcceptorCancelFileUpload:   {replayUnsafe: true, ackOnly: true},

		// KLEVerControl (4)
		MethodKLEVerChangeCreatePackage:           {replayUnsafe: true, ackOnly: true},
		MethodKLEVerDownloadDistributiveAsync:     {replayUnsafe: true},
		MethodKLEVerCancelDownloadDistributive:    {replayUnsafe: true, ackOnly: true},
		MethodKLEVerGetDownloadDistributiveResult: {rawDecode: true},

		// PackagesApi (63)
		MethodPackagesIsPackagePublished:              {},
		MethodPackagesPublishStandalone:               {replayUnsafe: true},
		MethodPackagesPublishStandaloneForRemoteWeb:   {replayUnsafe: true},
		MethodPackagesPublishMobileManifest:           {replayUnsafe: true},
		MethodPackagesPrePublishMobile:                {replayUnsafe: true},
		MethodPackagesPrePublishMobileForRemoteWeb:    {replayUnsafe: true},
		MethodPackagesPublishMobile:                   {replayUnsafe: true, ackOnly: true},
		MethodPackagesUnpublishMobile:                 {replayUnsafe: true, ackOnly: true},
		MethodPackagesCancelRecordNewPackage:          {replayUnsafe: true, ackOnly: true},
		MethodPackagesAllowSharedPrerequisitesInstall: {replayUnsafe: true, ackOnly: true},
		MethodPackagesResolvePackageLcid:              {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetUserAgreements:               {allowNull: true},
		MethodPackagesRecordVapmPackageAsync:          {replayUnsafe: true},
		MethodPackagesGetPackages:                     {allowNull: true},
		MethodPackagesRenamePackage:                   {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetIntranetFolderForNewPackage:  {},
		MethodPackagesRecordNewPackage:                {replayUnsafe: true},
		MethodPackagesRecordNewPackage2:               {replayUnsafe: true},
		MethodPackagesRemovePackage:                   {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetIntranetFolderForPackage:     {},
		MethodPackagesSSRead:                          {},
		MethodPackagesSSWrite:                         {replayUnsafe: true, ackOnly: true},
		MethodPackagesSSSectionOperation:              {replayUnsafe: true, ackOnly: true},
		MethodPackagesSSGetNames:                      {allowNull: true},
		MethodPackagesRemovePackage2:                  {replayUnsafe: true, rawDecode: true},
		MethodPackagesGetLoginScript:                  {},
		MethodPackagesGetLicenseKey:                   {rawDecode: true},
		MethodPackagesSetLicenseKey:                   {replayUnsafe: true, ackOnly: true},
		MethodPackagesReadPkgCfgFile:                  {},
		MethodPackagesWritePkgCfgFile:                 {replayUnsafe: true, ackOnly: true},
		MethodPackagesReadKpdFile:                     {},
		MethodPackagesGetKpdProfileString:             {},
		MethodPackagesWriteKpdProfileString:           {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetRebootOptionsEx:              {allowNull: true},
		MethodPackagesRecordNewPackageAsync:           {replayUnsafe: true},
		MethodPackagesGetPackageInfo:                  {},
		MethodPackagesGetIncompatibleAppsInfo:         {allowNull: true},
		MethodPackagesSetRemoveIncompatibleApps:       {replayUnsafe: true},
		MethodPackagesCreateExecutablePkgAsync:        {replayUnsafe: true},
		MethodPackagesCancelCreateExecutablePkg:       {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetExecutablePackages:           {allowNull: true},
		MethodPackagesDeleteExecutablePkg:             {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetPackages2:                    {allowNull: true},
		MethodPackagesGetPackageInfo2:                 {},
		MethodPackagesUpdateBasesInPackagesAsync:      {replayUnsafe: true},
		MethodPackagesCancelUpdateBasesInPackages:     {replayUnsafe: true, ackOnly: true},
		MethodPackagesRetranslateToVServerAsync:       {replayUnsafe: true},
		MethodPackagesGetMoveRuleInfo:                 {allowNull: true},
		MethodPackagesGetExecutablePkgFileAsync:       {replayUnsafe: true},
		MethodPackagesCancelGetExecutablePkgFile:      {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetEulaText:                     {rawDecode: true},
		MethodPackagesAcceptEulas:                     {replayUnsafe: true, ackOnly: true},
		MethodPackagesResetDefaultServerSettings:      {replayUnsafe: true},
		MethodPackagesAddExtendedSign:                 {replayUnsafe: true},
		MethodPackagesAddExtendedSignAsync:            {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetPackageInfoFromArchive:       {allowNull: true},
		MethodPackagesRecordNewPackage3:               {replayUnsafe: true},
		MethodPackagesRecordNewPackage3Async:          {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetPackagePlugin:                {allowNull: true},
		MethodPackagesUpdateCleanerFileAsync2:         {replayUnsafe: true},
		MethodPackagesCancelUpdateCleanerFileAsync:    {replayUnsafe: true, ackOnly: true},
		MethodPackagesGetPackageInfo3:                 {},
		MethodPackagesPublishStandaloneIos:            {replayUnsafe: true},

		// PatchParameters (5)
		MethodPatchParametersGetTemplate:    {allowNull: true},
		MethodPatchParametersSetValues:      {replayUnsafe: true, ackOnly: true},
		MethodPatchParametersGetValues:      {allowNull: true},
		MethodPatchParametersSetValuesByPkg: {replayUnsafe: true, ackOnly: true},
		MethodPatchParametersGetValuesByPkg: {allowNull: true},

		// AKPatches (2)
		MethodAKPatchesApprovePatch: {replayUnsafe: true},
		MethodAKPatchesForbidPatch:  {replayUnsafe: true},

		// IVapmSrvService (1)
		MethodIVapmSetProductAutoUpdateState: {replayUnsafe: true, ackOnly: true},

		// TrafficManager (4)
		MethodTrafficAddRestriction:    {replayUnsafe: true},
		MethodTrafficUpdateRestriction: {replayUnsafe: true},
		MethodTrafficDeleteRestriction: {replayUnsafe: true, ackOnly: true},
		MethodTrafficGetRestrictions:   {rawDecode: true},

		// UaControl (10)
		MethodUaGetAssignAutomatically:     {},
		MethodUaSetAssignAutomatically:     {replayUnsafe: true, ackOnly: true},
		MethodUaGetDefaultRegistrationInfo: {rawDecode: true},
		MethodUaRegisterUpdateAgent:        {replayUnsafe: true, ackOnly: true},
		MethodUaModifyUpdateAgent:          {replayUnsafe: true, ackOnly: true},
		MethodUaUnregisterUpdateAgent:      {replayUnsafe: true, ackOnly: true},
		MethodUaGetUpdateAgentInfo:         {rawDecode: true},
		MethodUaGetDisplayInfoForHost:      {rawDecode: true},
		MethodUaGetUpdateAgentsList:        {rawDecode: true},
		MethodUaRegisterDmzGateway:         {replayUnsafe: true, ackOnly: true},

		// Updates (4)
		MethodUpdatesGetInfo:          {allowNull: true},
		MethodUpdatesGetAvailableInfo: {rawDecode: true},
		MethodUpdatesRemove:           {replayUnsafe: true},
		MethodUpdatesRemoveCancel:     {replayUnsafe: true, ackOnly: true},

		// UpdComps (3)
		MethodUpdCompsUpdateAsync: {replayUnsafe: true, ackOnly: true},
		MethodUpdCompsAsyncUpdate: {replayUnsafe: true},
		MethodUpdCompsStop:        {replayUnsafe: true, ackOnly: true},

		// VapmControlApi (26)
		MethodVapmGetEulasIdsForPatchPrereqs:    {rawDecode: true},
		MethodVapmGetSupportedLcidsForPrereqs:   {rawDecode: true},
		MethodVapmDownloadPatchAsync:            {replayUnsafe: true, ackOnly: true},
		MethodVapmCancelDownloadPatch:           {replayUnsafe: true, ackOnly: true},
		MethodVapmGetDownloadPatchResult:        {rawDecode: true},
		MethodVapmGetDownloadPatchDataChunk:     {rawDecode: true},
		MethodVapmDeleteFilesForUpdates:         {replayUnsafe: true, ackOnly: true},
		MethodVapmDeleteFilesForAllMicrosoft:    {replayUnsafe: true, ackOnly: true},
		MethodVapmDeleteFilesForAll3rdParty:     {replayUnsafe: true, ackOnly: true},
		MethodVapmDeleteFilesForAllUpdates:      {replayUnsafe: true, ackOnly: true},
		MethodVapmCancelDeleteFilesForUpdates:   {replayUnsafe: true, ackOnly: true},
		MethodVapmGetAttributesSetVersionNum:    {},
		MethodVapmInitiateDownload:              {replayUnsafe: true, ackOnly: true},
		MethodVapmGetUpdateSupportedLangFilter:  {rawDecode: true},
		MethodVapmGetPendingRulesTasks:          {rawDecode: true},
		MethodVapmChangeApproval:                {replayUnsafe: true, ackOnly: true},
		MethodVapmGetEulasIdsForUpdates:         {rawDecode: true},
		MethodVapmGetEulaParams:                 {rawDecode: true},
		MethodVapmGetEulasInfo:                  {rawDecode: true},
		MethodVapmAcceptEulas:                   {replayUnsafe: true, ackOnly: true},
		MethodVapmDeclineEulas:                  {replayUnsafe: true, ackOnly: true},
		MethodVapmChangeVulnerabilityIgnorance:  {replayUnsafe: true, ackOnly: true},
		MethodVapmSetPackagesToFixVulnerability: {replayUnsafe: true, ackOnly: true},
		MethodVapmGetEulasIdsForVulnPatches:     {allowNull: true},
		MethodVapmGetEulasIdsForVulnPatches2:    {allowNull: true},
		MethodVapmIsVapmBaseReady:               {},

		// InvLicenseProducts (7)
		MethodInvLicGetProducts:   {allowNull: true},
		MethodInvLicAddProduct:    {replayUnsafe: true},
		MethodInvLicUpdateProduct: {replayUnsafe: true, ackOnly: true},
		MethodInvLicDeleteProduct: {replayUnsafe: true, ackOnly: true},
		MethodInvLicAddKey:        {replayUnsafe: true},
		MethodInvLicUpdateKey:     {replayUnsafe: true, ackOnly: true},
		MethodInvLicDeleteKey:     {replayUnsafe: true, ackOnly: true},

		// LicenseInfoSync (9)
		MethodLicenseInfoSyncSynchronize2:          {replayUnsafe: true},
		MethodLicenseInfoSyncTryToUnistallLicense:  {replayUnsafe: true, ackOnly: true},
		MethodLicenseInfoSyncIsLicForSaasValid2:    {replayUnsafe: true, ackOnly: true},
		MethodLicenseInfoSyncTryToInstallSaas2:     {replayUnsafe: true, ackOnly: true},
		MethodLicenseInfoSyncIsPCloudKey:           {},
		MethodLicenseInfoSyncIsPCloudKey2:          {},
		MethodLicenseInfoSyncAcquireKeysForProduct: {rawDecode: true},
		MethodLicenseInfoSyncAcquireKeys2:          {allowNull: true},
		MethodLicenseInfoSyncGetKeyDataForHost:     {allowNull: true},

		// LicenseKeys (11)
		MethodLicenseKeysInstallKey:                {replayUnsafe: true},
		MethodLicenseKeysUninstallKey:              {replayUnsafe: true, ackOnly: true},
		MethodLicenseKeysGetKeyData:                {allowNull: true},
		MethodLicenseKeysEnumKeys:                  {replayUnsafe: true, rawDecode: true},
		MethodLicenseKeysAcquireKeyHosts:           {replayUnsafe: true, rawDecode: true},
		MethodLicenseKeysAcquireKeyUsageStatistics: {allowNull: true},
		MethodLicenseKeysCheckIfSaasLicenseIsValid: {replayUnsafe: true, ackOnly: true},
		MethodLicenseKeysSaasTryToInstall:          {replayUnsafe: true, ackOnly: true},
		MethodLicenseKeysSaasTryToUninstall:        {replayUnsafe: true, ackOnly: true},
		MethodLicenseKeysAdjustKey:                 {replayUnsafe: true, ackOnly: true},
		MethodLicenseKeysDownloadKeyFiles:          {replayUnsafe: true, allowNull: true},

		// LicensePolicy (3)
		MethodLicensePolicyIsLimitedMode:       {},
		MethodLicensePolicyGetTotalLicenseCnt:  {},
		MethodLicensePolicyGetFreeLicenseCount: {},
	}
}
