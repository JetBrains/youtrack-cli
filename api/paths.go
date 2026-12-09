package api

const (
	// Admin / Global Settings
	pathAdminGlobalSettings = "/api/admin/globalSettings"
	pathAdminFeatureFlags   = "/api/admin/featureFlags"
	pathAdminFeatureFlag    = "/api/admin/featureFlags/%s"
	pathConfig              = "/api/config"
	pathAdminPluginUsages   = "/api/admin/pluginUsages"
	pathAdminPluginUsage    = "/api/admin/pluginUsages/%s"

	// Apps
	pathAdminApps = "/api/admin/apps"
	pathAdminApp  = "/api/admin/apps/%s"

	// Articles
	pathArticles                = "/api/articles"
	pathArticle                 = "/api/articles/%s"
	pathArticleAttachments      = "/api/articles/%s/attachments"
	pathArticleAttachment       = "/api/articles/%s/attachments/%s"
	pathArticleComments         = "/api/articles/%s/comments"
	pathArticleComment          = "/api/articles/%s/comments/%s"
	pathArticleCommentReactions = "/api/articles/%s/comments/%s/reactions"
	pathArticleCommentReaction  = "/api/articles/%s/comments/%s/reactions/%s"
	pathArticleTags             = "/api/articles/%s/tags"
	pathArticleTextMetadata     = "/api/articles/%s/textMetadatas/%s"
	pathArticleTag              = "/api/articles/%s/tags/%s"

	// Boards (Agiles) / Sprints
	pathBoards       = "/api/agiles"
	pathBoard        = "/api/agiles/%s"
	pathBoardSprints = "/api/agiles/%s/sprints"
	pathBoardSprint  = "/api/agiles/%s/sprints/%s"

	// Whiteboards
	pathPlanningCanvases    = "/api/planningCanvases"
	pathPlanningCanvas      = "/api/planningCanvases/%s"
	pathPlanningCanvasCards = "/api/planningCanvases/%s/cards"
	pathPlanningCanvasCard  = "/api/planningCanvases/%s/cards/%s"
	pathPlanningCanvasLinks = "/api/planningCanvases/%s/links"

	// Dashboards
	pathDashboards = "/api/dashboards"
	pathDashboard  = "/api/dashboards/%s"

	// Custom Fields / Bundles
	pathAdminCustomFields      = "/api/admin/customFieldSettings/customFields"
	pathAdminCustomField       = "/api/admin/customFieldSettings/customFields/%s"
	pathAdminCustomFieldBundle = "/api/admin/customFieldSettings/customFields/%s/fieldDefaults/bundle"
	pathAdminBundles           = "/api/admin/customFieldSettings/bundles/%s"
	pathAdminBundle            = "/api/admin/customFieldSettings/bundles/%s/%s"
	pathAdminBundleValues      = "/api/admin/customFieldSettings/bundles/%s/%s/values"
	pathAdminWorkItemTypes     = "/api/admin/timeTrackingSettings/workItemTypes"
	pathAdminWorkTimeSettings  = "/api/admin/timeTrackingSettings/workTimeSettings"

	// Groups
	pathGroups       = "/api/groups"
	pathGroup        = "/api/groups/%s"
	pathGroupMembers = "/api/groups/%s/ownUsers"
	pathGroupMember  = "/api/groups/%s/ownUsers/%s"

	// Issues
	pathIssues                = "/api/issues"
	pathIssue                 = "/api/issues/%s"
	pathIssueComments         = "/api/issues/%s/comments"
	pathIssueComment          = "/api/issues/%s/comments/%s"
	pathIssueCommentReactions = "/api/issues/%s/comments/%s/reactions"
	pathIssueCommentReaction  = "/api/issues/%s/comments/%s/reactions/%s"
	pathIssueLinks            = "/api/issues/%s/links"
	pathIssueLink             = "/api/issues/%s/links/%s"
	pathIssueLinkTypeIssues   = "/api/issues/%s/links/%s/issues"
	pathIssueLinkTypeIssue    = "/api/issues/%s/links/%s/issues/%s"
	pathIssueTags             = "/api/issues/%s/tags"
	pathIssueTag              = "/api/issues/%s/tags/%s"
	pathIssueAttachments      = "/api/issues/%s/attachments"
	pathIssueAttachment       = "/api/issues/%s/attachments/%s"
	pathIssueWorkItems        = "/api/issues/%s/timeTracking/workItems"
	pathIssueWorkItem         = "/api/issues/%s/timeTracking/workItems/%s"
	pathIssueActivities       = "/api/issues/%s/activities"
	pathIssueSprints          = "/api/issues/%s/sprints"
	pathIssueVCSChanges       = "/api/issues/%s/vcsChanges"
	pathIssueVCSChange        = "/api/issues/%s/vcsChanges/%s"
	pathIssueFields           = "/api/issues/%s/customFields"
	pathIssueField            = "/api/issues/%s/customFields/%s"
	pathIssueDrafts           = "/api/users/%s/drafts"
	pathIssueWatchers         = "/api/issues/%s/watchers"
	pathIssueVoters           = "/api/issues/%s/voters"
	pathIssueLinkTypes        = "/api/issueLinkTypes"
	pathIssuesGetterCount     = "/api/issuesGetter/count"
	pathCommands              = "/api/commands"
	pathCommandsAssist        = "/api/commands/assist"

	// Organizations
	pathAdminOrganizations = "/api/admin/organizations"
	pathAdminOrganization  = "/api/admin/organizations/%s"

	// Projects
	pathAdminProjects              = "/api/admin/projects"
	pathAdminProject               = "/api/admin/projects/%s"
	pathAdminProjectFields         = "/api/admin/projects/%s/fields"
	pathAdminProjectField          = "/api/admin/projects/%s/fields/%s"
	pathAdminProjectTeam           = "/api/admin/projects/%s/team"
	pathAdminProjectTeamOwnUsers   = "/api/admin/projects/%s/team/ownUsers"
	pathAdminProjectTeamOwnUser    = "/api/admin/projects/%s/team/ownUsers/%s"
	pathAdminProjectTeamGroups     = "/api/admin/projects/%s/team/groups"
	pathAdminProjectTeamGroup      = "/api/admin/projects/%s/team/groups/%s"
	pathAdminProjectWorkflows      = "/api/admin/projects/%s/workflows"
	pathAdminProjectTimeTracking   = "/api/admin/projects/%s/timeTrackingSettings"
	pathAdminProjectTemplates      = "/api/admin/projectTemplates"
	pathAdminProjectHelpDesk       = "/api/admin/projects/%s/plugins/helpDeskSettings"
	pathAdminProjectHelpDeskAgents = "/api/admin/projects/%s/plugins/helpDeskSettings/agents"

	// Gantt Charts
	pathGanttCharts    = "/api/gantts"
	pathGanttChart     = "/api/gantts/%s"
	pathGanttResources = "/api/gantts/%s/members"
	pathGanttResource  = "/api/gantts/%s/members/%s"

	// Roles / Permissions
	pathRoles         = "/api/roles"
	pathRole          = "/api/roles/%s"
	pathPermissions   = "/api/permissions"
	pathAssignedRoles = "/api/assignedRoles"
	pathAssignedRole  = "/api/assignedRoles/%s"

	// Saved Searches
	pathSavedQueries = "/api/savedQueries"
	pathSavedQuery   = "/api/savedQueries/%s"

	// Tags
	pathTags      = "/api/tags"
	pathTag       = "/api/tags/%s"
	pathTagIssues = "/api/tags/%s/issues"

	// Users
	pathUsers                    = "/api/users"
	pathUser                     = "/api/users/%s"
	pathUserMe                   = "/api/users/me"
	pathUserProfileGeneral       = "/api/users/%s/profiles/general"
	pathUserProfileAppearance    = "/api/users/%s/profiles/appearance"
	pathUserProfileNotifications = "/api/users/%s/profiles/notifications"
	pathUserProfileGrazie        = "/api/users/%s/profiles/grazie"
	pathUserProfileArticles      = "/api/users/%s/profiles/articles"
	pathUserProfileIssuesList    = "/api/users/%s/profiles/issuesList"
	pathUserProfileTips          = "/api/users/%s/profiles/tips"
	pathUserProfileTimeTracking  = "/api/users/%s/profiles/timetracking"
	pathUserProfileProperties    = "/api/users/%s/profiles/propertiesProfile/properties"
	pathUserTags                 = "/api/users/%s/tags"
	pathUserDrafts               = "/api/users/%s/drafts"
	pathUserDraft                = "/api/users/%s/drafts/%s"
	pathUserDraftField           = "/api/users/%s/drafts/%s/fields/%s"
	pathUserArticleDrafts        = "/api/users/%s/articleDrafts"

	// Workflows
	pathAdminWorkflows              = "/api/admin/workflows"
	pathAdminWorkflow               = "/api/admin/workflows/%s"
	pathAdminWorkflowRules          = "/api/admin/workflows/%s/rules"
	pathAdminWorkflowRule           = "/api/admin/workflows/%s/rules/%s"
	pathAdminWorkflowsRestoreStatus = "/api/admin/workflows/restoreStatus"
)
