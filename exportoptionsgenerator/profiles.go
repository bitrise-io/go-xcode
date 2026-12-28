package exportoptionsgenerator

import "github.com/bitrise-io/go-xcode/v2/profileutil"

// ProvisioningProfileProvider can list profile infos.
type ProvisioningProfileProvider interface {
	ListProvisioningProfiles() ([]profileutil.ProvisioningProfileInfoModel, error)
}

// LocalProvisioningProfileProvider ...
type LocalProvisioningProfileProvider struct {
	profileReader profileutil.ProfileReader
}

// NewLocalProvisioningProfileProvider ...
func NewLocalProvisioningProfileProvider(profileReader profileutil.ProfileReader) LocalProvisioningProfileProvider {
	return LocalProvisioningProfileProvider{
		profileReader: profileReader,
	}
}

// ListProvisioningProfiles ...
func (p LocalProvisioningProfileProvider) ListProvisioningProfiles() ([]profileutil.ProvisioningProfileInfoModel, error) {
	return p.profileReader.InstalledProvisioningProfileInfos(profileutil.ProfileTypeIos)
}
