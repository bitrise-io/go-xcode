package codesigngroup

import (
	"github.com/bitrise-io/go-xcode/exportoptions"
	"github.com/bitrise-io/go-xcode/v2/plistutil"
	"github.com/bitrise-io/go-xcode/v2/profileutil"
)

// SelectableCodeSignGroupFilter ...
type SelectableCodeSignGroupFilter func(group *SelectableCodeSignGroup) bool

// Filter ...
func Filter(groups []SelectableCodeSignGroup, filterFunc SelectableCodeSignGroupFilter) []SelectableCodeSignGroup {
	if filterFunc == nil {
		return groups
	}

	var filteredGroups []SelectableCodeSignGroup
	for _, group := range groups {
		if filterFunc(&group) {
			filteredGroups = append(filteredGroups, group)
		}
	}

	return filteredGroups
}

// CreateEntitlementsSelectableCodeSignGroupFilter ...
func CreateEntitlementsSelectableCodeSignGroupFilter(bundleIDEntitlementsMap map[string]plistutil.PlistData) SelectableCodeSignGroupFilter {
	return createProfileFilter(func(bundleID string, profile profileutil.ProvisioningProfileInfoModel) bool {
		missingEntitlements := profileutil.MatchTargetAndProfileEntitlements(bundleIDEntitlementsMap[bundleID], profile.Entitlements, profile.Type)
		return len(missingEntitlements) == 0
	})
}

// CreateExportMethodSelectableCodeSignGroupFilter ...
func CreateExportMethodSelectableCodeSignGroupFilter(exportMethod exportoptions.Method) SelectableCodeSignGroupFilter {
	return createProfileFilter(func(_ string, profile profileutil.ProvisioningProfileInfoModel) bool {
		return profile.ExportType == exportMethod
	})
}

// CreateTeamSelectableCodeSignGroupFilter ...
func CreateTeamSelectableCodeSignGroupFilter(teamID string) SelectableCodeSignGroupFilter {
	return func(group *SelectableCodeSignGroup) bool {
		return group.Certificate.TeamID == teamID
	}
}

// CreateNotXcodeManagedSelectableCodeSignGroupFilter ...
func CreateNotXcodeManagedSelectableCodeSignGroupFilter() SelectableCodeSignGroupFilter {
	return createProfileFilter(func(_ string, profile profileutil.ProvisioningProfileInfoModel) bool {
		return !profile.IsXcodeManaged()
	})
}

// createProfileFilter keeps only the matching profiles of a group and rejects the group if any bundle ID is left without a profile.
func createProfileFilter(matches func(bundleID string, profile profileutil.ProvisioningProfileInfoModel) bool) SelectableCodeSignGroupFilter {
	return func(group *SelectableCodeSignGroup) bool {
		filteredBundleIDProfilesMap := map[string][]profileutil.ProvisioningProfileInfoModel{}

		for bundleID, profiles := range group.BundleIDProfilesMap {
			var filteredProfiles []profileutil.ProvisioningProfileInfoModel
			for _, profile := range profiles {
				if matches(bundleID, profile) {
					filteredProfiles = append(filteredProfiles, profile)
				}
			}

			if len(filteredProfiles) == 0 {
				return false
			}

			filteredBundleIDProfilesMap[bundleID] = filteredProfiles
		}

		group.BundleIDProfilesMap = filteredBundleIDProfilesMap
		return true
	}
}
