package provider

import (
	"net/url"
	"strings"
)

const (
	enterpriseOrganizationsPath = "/v3/enterprise/organizations"
	organizationsPath           = "/v3/organizations"
)

func organizationPath(orgID string) string {
	return enterpriseOrganizationsPath + "/" + url.PathEscape(orgID)
}

func orgGitPermissionsPath(orgID string) string {
	return organizationPath(orgID) + "/git-providers/permissions"
}

func orgGitPermissionPath(orgID, gitPermissionID string) string {
	return orgGitPermissionsPath(orgID) + "/" + url.PathEscape(gitPermissionID)
}

func orgPlaybooksPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/playbooks"
}

func orgPlaybookPath(orgID, playbookID string) string {
	return orgPlaybooksPath(orgID) + "/" + url.PathEscape(playbookID)
}

func orgKnowledgeNotesPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/knowledge/notes"
}

func orgKnowledgeFoldersPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/knowledge/folders"
}

func orgKnowledgeNotePath(orgID, noteID string) string {
	return orgKnowledgeNotesPath(orgID) + "/" + url.PathEscape(noteID)
}

func orgSecretsPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/secrets"
}

func orgSecretPath(orgID, secretID string) string {
	return orgSecretsPath(orgID) + "/" + url.PathEscape(secretID)
}

func orgSchedulesPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/schedules"
}

func orgSchedulePath(orgID, scheduleID string) string {
	return orgSchedulesPath(orgID) + "/" + url.PathEscape(scheduleID)
}

func orgAutomationsPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/automations"
}

func orgAutomationPath(orgID, automationID string) string {
	return orgAutomationsPath(orgID) + "/" + url.PathEscape(automationID)
}

func orgOncallPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/oncall"
}

func orgOncallRespondersPath(orgID string) string {
	return orgOncallPath(orgID) + "/responders"
}

func orgOncallResponderPath(orgID, responderID string) string {
	return orgOncallRespondersPath(orgID) + "/" + url.PathEscape(responderID)
}

const (
	enterpriseGitConnectionsPath     = "/v3/enterprise/git-providers/connections"
	enterpriseRolesPath              = "/v3/enterprise/roles"
	enterpriseIPAccessListPath       = "/v3/enterprise/ip-access-list"
	enterpriseOrgGroupLimitsPath     = "/v3/enterprise/org-group-limits"
	enterpriseIdpGroupsPath          = "/v3/enterprise/idp-groups"
	enterpriseMemberIdpGroups        = "/v3/enterprise/members/idp-groups"
	enterprisePlaybooksPath          = "/v3/enterprise/playbooks"
	enterpriseKnowledgeNotesPath     = "/v3/enterprise/knowledge/notes"
	enterpriseMemberUsersPath        = "/v3/enterprise/members/users"
	enterpriseMemberServiceUsersPath = "/v3/enterprise/members/service-users"
)

func enterprisePlaybookPath(playbookID string) string {
	return enterprisePlaybooksPath + "/" + url.PathEscape(playbookID)
}

func enterpriseKnowledgeNotePath(noteID string) string {
	return enterpriseKnowledgeNotesPath + "/" + url.PathEscape(noteID)
}

func enterpriseMemberUserPath(userID string) string {
	return enterpriseMemberUsersPath + "/" + url.PathEscape(userID)
}

func enterpriseMemberServiceUserPath(serviceUserID string) string {
	return enterpriseMemberServiceUsersPath + "/" + url.PathEscape(serviceUserID)
}

// The API key endpoints are only served under v3beta1.
func enterpriseServiceUserAPIKeysPath(serviceUserID string) string {
	return "/v3beta1/enterprise/service-users/" + url.PathEscape(serviceUserID) + "/api-keys"
}

func enterpriseServiceUserAPIKeyPath(serviceUserID, apiKeyID string) string {
	return enterpriseServiceUserAPIKeysPath(serviceUserID) + "/" + url.PathEscape(apiKeyID)
}

// The security-profile endpoints are only served under v3beta1.
const (
	enterpriseSecurityProfilesPath        = "/v3beta1/enterprise/security-profiles"
	enterpriseSecurityProfileSettingsPath = "/v3beta1/enterprise/security-profile-settings"
	betaOrganizationsPath                 = "/v3beta1/organizations"
)

// The webhook IP access list endpoint is only served under v3beta1.
const enterpriseWebhookIPAccessListPath = "/v3beta1/enterprise/ip-access-list/webhooks"

func enterpriseSecurityProfilePath(profileID string) string {
	return enterpriseSecurityProfilesPath + "/" + url.PathEscape(profileID)
}

func orgSecurityProfilesPath(orgID string) string {
	return betaOrganizationsPath + "/" + url.PathEscape(orgID) + "/security-profiles"
}

func orgSecurityProfilePath(orgID, profileID string) string {
	return orgSecurityProfilesPath(orgID) + "/" + url.PathEscape(profileID)
}

func orgSecurityProfileSettingsPath(orgID string) string {
	return betaOrganizationsPath + "/" + url.PathEscape(orgID) + "/security-profile-settings"
}

func orgMemberUserPath(orgID, userID string) string {
	return organizationPath(orgID) + "/members/users/" + url.PathEscape(userID)
}

func orgMemberServiceUserPath(orgID, serviceUserID string) string {
	return organizationPath(orgID) + "/members/service-users/" + url.PathEscape(serviceUserID)
}

func orgTagsPath(orgID string) string {
	return organizationPath(orgID) + "/tags"
}

func orgDefaultTagPath(orgID string) string {
	return orgTagsPath(orgID) + "/default"
}

func enterpriseIdpGroupPath(name string) string {
	return enterpriseIdpGroupsPath + "/" + url.PathEscape(name)
}

func enterpriseMemberIdpGroupPath(name string) string {
	return enterpriseMemberIdpGroups + "/" + url.PathEscape(name)
}

func orgMemberIdpGroupsPath(orgID string) string {
	return organizationPath(orgID) + "/members/idp-groups"
}

func orgMemberIdpGroupPath(orgID, name string) string {
	return orgMemberIdpGroupsPath(orgID) + "/" + url.PathEscape(name)
}

const enterpriseBlueprintsPath = "/v3/enterprise/snapshot-setup/blueprints"

func enterpriseBlueprintPath(blueprintID string) string {
	return enterpriseBlueprintsPath + "/" + url.PathEscape(blueprintID)
}

func orgBlueprintsPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/snapshot-setup/blueprints"
}

func orgBlueprintPath(orgID, blueprintID string) string {
	return orgBlueprintsPath(orgID) + "/" + url.PathEscape(blueprintID)
}

func orgIndexedRepositoriesPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/repositories/indexing"
}

// orgRepositoryIndexingPath escapes each segment of the repository path
// ("owner/repo") separately: the API matches the slashes literally.
func orgRepositoryIndexingPath(orgID, repositoryPath string) string {
	segments := strings.Split(repositoryPath, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return organizationsPath + "/" + url.PathEscape(orgID) + "/repositories/" + strings.Join(segments, "/") + "/indexing"
}

func orgRepositoriesPath(orgID string) string {
	return organizationsPath + "/" + url.PathEscape(orgID) + "/repositories"
}

// blueprintFilesPath returns the files path of an org/repo blueprint, or of
// the enterprise blueprint when orgID is empty.
func blueprintFilesPath(orgID, blueprintID string) string {
	if orgID == "" {
		return enterpriseBlueprintPath(blueprintID) + "/files"
	}
	return orgBlueprintPath(orgID, blueprintID) + "/files"
}
