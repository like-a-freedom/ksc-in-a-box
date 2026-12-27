package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (m *Mobile) PkiEnabled(ctx context.Context) (bool, error) {
	var out bool
	err := m.client.runExtOp(ctx, OpCheckMdmPkiEnabled, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.CheckMdmPkiEnabled(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check MDM PKI status", err)
	}
	return out, nil
}

func (m *Mobile) IssuanceSettings(ctx context.Context) ([]kscapi.MdmIssuanceSettings, error) {
	var out []kscapi.MdmIssuanceSettings
	err := m.client.runExtOp(ctx, OpGetMdmIssuanceSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMdmIssuanceSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get MDM issuance settings", err)
	}
	return out, nil
}

func (m *Mobile) CommandsLibrary(ctx context.Context) ([]kscapi.MobileCommandDef, error) {
	var out []kscapi.MobileCommandDef
	err := m.client.runExtOp(ctx, OpGetMobileCommandsLibrary, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileCommandsLibrary(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list mobile commands library", err)
	}
	return out, nil
}

func (m *Mobile) SafeBrowserAutoinstall(ctx context.Context) (bool, error) {
	var out bool
	err := m.client.runExtOp(ctx, OpGetMobileSafeBrowserAutoinst, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileSafeBrowserAutoinstall(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get safe browser autoinstall flag", err)
	}
	return out, nil
}

func (m *Mobile) UnacceptedEulaIDs(ctx context.Context) (any, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpGetMobileNotAcceptedEulaIDs, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileNotAcceptedEulaIDs(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list unaccepted mobile EULAs", err)
	}
	return decodeRawValue(out)
}

func (m *Mobile) Devices(ctx context.Context) (any, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpGetMobileDevices, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileDevices(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list mobile devices", err)
	}
	return decodeRawValue(out)
}

func (m *Mobile) DeleteDevice(ctx context.Context, deviceID int) error {
	return m.client.runExtOp(ctx, OpDeleteMobileDevice, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.DeleteMobileDevice(ctx, b, deviceID)
	})
}

func (m *Mobile) CertPoolCtrlGetCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpCertPoolCtrlGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.CertPoolCtrlGetCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete CertPoolCtrlGetCertificateInfo", err)
	}
	return out, nil
}

func (m *Mobile) CertPoolCtrlSetCertificateGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpCertPoolCtrlSetCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.CertPoolCtrlSetCertificate(ctx, b, params)
	})
}

func (m *Mobile) CertPoolCtrl2GetCertificateInfoDetailsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpCertPoolCtrl2GetCertificateInfoDetails, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.CertPoolCtrl2GetCertificateInfoDetails(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete CertPoolCtrl2GetCertificateInfoDetails", err)
	}
	return out, nil
}

func (m *Mobile) IOsMdmCertOpenCanInstallCertificateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpIOsMdmCertOpenApiCanInstallCertificate, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.IOsMdmCertOpenCanInstallCertificate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IOsMdmCertOpenCanInstallCertificate", err)
	}
	return out, nil
}

func (m *Mobile) IOsMdmCertOpenGenerateReserveServerCertificateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpIOsMdmCertOpenApiGenerateReserveServerCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.IOsMdmCertOpenGenerateReserveServerCertificate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IOsMdmCertOpenGenerateReserveServerCertificate", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlSetCertificateAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiSetCertificateAsync2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlSetCertificateAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlSetCertificateAsync2", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCancelSetCertificate2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpMdmCertCtrlApiCancelSetCertificate2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlCancelSetCertificate2(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlGeneratePackageAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGeneratePackageAsync2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGeneratePackageAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGeneratePackageAsync2", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCancelGeneratePackage2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpMdmCertCtrlApiCancelGeneratePackage2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlCancelGeneratePackage2(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlRenewCertificateGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpMdmCertCtrlApiRenewCertificate, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlRenewCertificate(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlSetCertificateTagGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiSetCertificateTag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlSetCertificateTag(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlSetCertificateTag", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetRestoreDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGetRestoreData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetRestoreData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetRestoreData", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlDeleteCertificatesGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpMdmCertCtrlApiDeleteCertificates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlDeleteCertificates(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlGetCertificatePublicGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGetCertificatePublic, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetCertificatePublic(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetCertificatePublic", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCheckPkiAccountGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiCheckPkiAccount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlCheckPkiAccount(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlCheckPkiAccount", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPkiTemplatesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGetPkiTemplates, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPkiTemplates(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPkiTemplates", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPkiTemplatesByEKUGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGetPkiTemplatesByEKU, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPkiTemplatesByEKU(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPkiTemplatesByEKU", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlUpdateIssuanceSettingsGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpMdmCertCtrlApiUpdateIssuanceSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlUpdateIssuanceSettings(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlGetIssuanceSettingsByTypeGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGetIssuanceSettingsByType, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetIssuanceSettingsByType(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetIssuanceSettingsByType", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPackagesByPackageProductGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGetPackagesByPackageProduct, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPackagesByPackageProduct(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPackagesByPackageProduct", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCheckMailNotificationSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiCheckMailNotificationSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlCheckMailNotificationSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlCheckMailNotificationSettings", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPkiAgentSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpMdmCertCtrlApiGetPkiAgentSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPkiAgentSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPkiAgentSettings", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlSetPkiAgentSettingsGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpMdmCertCtrlApiSetPkiAgentSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlSetPkiAgentSettings(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesUpdateDeviceGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiUpdateDevice, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesUpdateDevice(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesGetDeviceGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetDevice, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetDevice(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetDevice", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetLatestDeviceActivityDateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetLatestDeviceActivityDate, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetLatestDeviceActivityDate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetLatestDeviceActivityDate", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGlueDevicesGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiGlueDevices, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesGlueDevices(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesCreateEnrollmentPackageGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiCreateEnrollmentPackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackage", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackagesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetEnrollmentPackages, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackages(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackages", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackagesExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetEnrollmentPackagesEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackagesEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackagesEx", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackageGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetEnrollmentPackage, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackage", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackageExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetEnrollmentPackageEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackageEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackageEx", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesDeleteEnrollmentPackageGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiDeleteEnrollmentPackage, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesDeleteEnrollmentPackage(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesGetEnrollmentPackageFileInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetEnrollmentPackageFileInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackageFileInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackageFileInfo", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackageFileDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetEnrollmentPackageFileData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackageFileData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackageFileData", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesPostCommandGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiPostCommand, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesPostCommand(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesPostCommand2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiPostCommand2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesPostCommand2(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesRecallCommandGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiRecallCommand, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesRecallCommand(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesRecallCommand", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetCommandsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetCommands, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetCommands(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetCommands", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetCommandsAllGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetCommandsAll, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetCommandsAll(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetCommandsAll", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesDeleteCommandGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiDeleteCommand, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesDeleteCommand(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesDeleteCommand", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetDecipheredCommandListGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetDecipheredCommandList, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetDecipheredCommandList(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetDecipheredCommandList", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGenerateQRCodeGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGenerateQRCode, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGenerateQRCode(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGenerateQRCode", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetJournalRecordsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetJournalRecords, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetJournalRecords(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetJournalRecords", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetSyncInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetSyncInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetSyncInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetSyncInfo", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetMobileAgentSettingStorageDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetMobileAgentSettingStorageData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetMobileAgentSettingStorageData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetMobileAgentSettingStorageData", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackage2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiCreateEnrollmentPackage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackage2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackage2", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackage2ExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiCreateEnrollmentPackage2Ex, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackage2Ex(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackage2Ex", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackagesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiCreateEnrollmentPackages, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackages(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackages", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackagesMultiGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiCreateEnrollmentPackagesMulti, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackagesMulti(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackagesMulti", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetDevicesExtraDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetDevicesExtraData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetDevicesExtraData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetDevicesExtraData", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesSetSafeBrowserAutoinstallFlagGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiSetSafeBrowserAutoinstallFlag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesSetSafeBrowserAutoinstallFlag(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesSspLoginAllowedGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiSspLoginAllowed, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesSspLoginAllowed(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesGenerateQRCodeMultiGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGenerateQRCodeMulti, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGenerateQRCodeMulti(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGenerateQRCodeMulti", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetJournalRecords2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetJournalRecords2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetJournalRecords2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetJournalRecords2", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetJournalCommandResultGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetJournalCommandResult, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetJournalCommandResult(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetJournalCommandResult", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesSaveEulaAndAcceptGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpUserDevicesApiSaveEulaAndAccept, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesSaveEulaAndAccept(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesIsEulaAcceptedGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiIsEulaAccepted, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesIsEulaAccepted(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesIsEulaAccepted", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetHostsUmdmInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpUserDevicesApiGetHostsUmdmInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetHostsUmdmInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetHostsUmdmInfo", err)
	}
	return out, nil
}
