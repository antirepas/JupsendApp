package routes

import (
	"html/template"
	"net/http"

	"emailtracker.com/util"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	wireProvisionNotifications()
	server.SetFuncMap(template.FuncMap{
		"assetURL": func(path string) string {
			return path + "?v=" + util.StaticAssetVersion()
		},
	})
	server.LoadHTMLFiles(
		"templates/partials/head.html",
		"templates/partials/sidebar.html",
		"templates/partials/page_shell_start.html",
		"templates/partials/page_shell_end.html",
		"templates/partials/reply_pro_note.html",
		"templates/partials/campaign_deliverability.html",
		"templates/partials/campaign_watcher_analytics.html",
		"templates/partials/campaign_workspace_nav.html",
		"templates/partials/campaign_file_arrows.html",
		"templates/partials/workflow_archive_modal.html",
		"templates/partials/contact_import_map_modal.html",
		"templates/partials/inbox_pane.html",
		"templates/auth_login.html",
		"templates/auth_signup.html",
		"templates/pricing_plan.html",
		"templates/onboarding_activating.html",
		"templates/onboarding_domain.html",
		"templates/onboarding_domain_status.html",
		"templates/ops_provisioning.html",
		"templates/mailboxes.html",
		"templates/mailboxes_buy.html",
		"templates/mailboxes_buy_domain.html",
		"templates/settings.html",
		"templates/billing.html",
		"templates/dashboard.html",
		"templates/library.html",
		"templates/library_sheet.html",
		"templates/inbox.html",
		"templates/inbox_thread.html",
		"templates/inbox_compose.html",
		"templates/templates_list.html",
		"templates/templates_form.html",
		"templates/contacts_list.html",
		"templates/contacts_interested.html",
		"templates/contacts_list_detail.html",
		"templates/contacts_form.html",
		"templates/contact_detail.html",
		"templates/contact_reply.html",
		"templates/sends_list.html",
		"templates/send_form.html",
		"templates/sends_detail.html",
		"templates/campaigns_list.html",
		"templates/campaigns_form.html",
		"templates/campaigns_detail.html",
		"templates/campaigns_workflow_graph.html",
		"templates/campaigns_workflow_analytics_graph.html",
		"templates/campaigns_analytics.html",
		"templates/campaigns_workflow_analytics.html",
		"templates/campaigns_hybrid_analytics.html",
		"templates/workflows_list.html",
		"templates/workflows_form.html",
		"templates/workflows_builder.html",
		"templates/workflows_analytics.html",
		"templates/suppressions_list.html",
		"templates/partials/contact_import_map_modal.html",
		"templates/partials/page_playbook.html",
		"templates/guides_index.html",
		"templates/guide_getting_started.html",
		"templates/guide_gmail.html",
		"templates/guide_contacts.html",
		"templates/guide_templates.html",
		"templates/guide_campaigns.html",
		"templates/guide_workflows.html",
		"templates/guide_mailboxes.html",
		"templates/guide_sends.html",
		"templates/guide_interested.html",
		"templates/guide_analytics.html",
		"templates/unsubscribe_confirm.html",
		"templates/error.html",
	)
	server.Static("/static", "./static")

	server.GET("/healthz", Healthz)

	server.GET("/login", RedirectIfAuthed(), LoginPage)
	server.POST("/login", RedirectIfAuthed(), LoginSubmit)
	server.GET("/signup", RedirectIfAuthed(), SignupPage)
	server.POST("/signup", RedirectIfAuthed(), SignupSubmit)
	server.POST("/logout", Logout)

	// Plan-first onboarding (3 separate URLs) + Google OAuth sign-in.
	server.GET("/signup/:plan", RedirectIfAuthed(), SignupPlanPage)
	server.GET("/auth/google/login", AppGoogleLoginStart)
	server.GET("/auth/google/start", AppGoogleStart)
	server.GET("/auth/google/callback", AppGoogleCallback)
	server.POST("/auth/dev/login", RedirectIfAuthed(), DevLogin)
	onboarding := server.Group("/")
	onboarding.Use(RequireAuth())
	{
		onboarding.GET("/onboarding/activate", OnboardingActivatePage)
	}

	mailboxOnboarding := server.Group("/")
	mailboxOnboarding.Use(RequireAuth(), RequireSubscription())
	{
		mailboxOnboarding.GET("/onboarding/domain", OnboardingDomainPage)
		mailboxOnboarding.POST("/onboarding/domain/search", OnboardingDomainSearch)
		mailboxOnboarding.POST("/onboarding/domain/purchase", OnboardingDomainPurchase)
		mailboxOnboarding.POST("/onboarding/domain/connect", OnboardingDomainConnect)
		mailboxOnboarding.GET("/onboarding/domain/status", OnboardingDomainStatus)
		mailboxOnboarding.GET("/mailboxes", MailboxesPage)
		mailboxOnboarding.GET("/mailboxes/smtp-check-all", MailboxesSMTPCheckAll)
		mailboxOnboarding.POST("/mailboxes/attach", MailboxesAttachManual)
		mailboxOnboarding.GET("/mailboxes/buy", MailboxesBuyPage)
		mailboxOnboarding.POST("/mailboxes/buy/checkout", MailboxesBuyCheckout)
		mailboxOnboarding.GET("/mailboxes/domains/buy", MailboxesBuyDomainPage)
		mailboxOnboarding.POST("/mailboxes/domains/buy/search", MailboxesBuyDomainSearch)
		mailboxOnboarding.POST("/mailboxes/domains/buy/checkout", MailboxesBuyDomainCheckout)
		mailboxOnboarding.POST("/mailboxes/:id/default", MailboxesSetDefault)
		mailboxOnboarding.POST("/mailboxes/:id/from-name", MailboxesUpdateFromName)
		mailboxOnboarding.POST("/mailboxes/:id/credentials", MailboxesUpdateCredentials)
		mailboxOnboarding.POST("/mailboxes/:id/credentials/refresh", MailboxesRefreshCredentials)
		mailboxOnboarding.GET("/mailboxes/:id/password", MailboxesRevealPassword)
		mailboxOnboarding.POST("/mailboxes/:id/smtp-check", MailboxesSMTPCheck)
		mailboxOnboarding.POST("/mailboxes/:id/dns-check", MailboxesDNSCheck)
		mailboxOnboarding.POST("/mailboxes/:id/mail-tester", MailboxesMailTester)
		mailboxOnboarding.POST("/mailboxes/:id/relink-inboxkit", MailboxesRelinkInboxKit)
		mailboxOnboarding.POST("/mailboxes/:id/warmup", MailboxesUpdateWarmup)
		mailboxOnboarding.POST("/mailboxes/:id/cancel", MailboxesCancel)
		mailboxOnboarding.POST("/mailboxes/:id/forwarding", MailboxesForwarding)
		mailboxOnboarding.POST("/mailboxes/:id/delete", MailboxesDelete)
	}

	v1 := server.Group("/api/v1")
	v1.GET("/track/open/:id", TrackOpen)
	v1.HEAD("/track/open/:id", TrackOpen)
	v1.GET("/track/click/:id", TrackClick)
	v1.HEAD("/track/click/:id", TrackClick)
	v1.POST("/webhooks/whop", WhopWebhook)
	v1.GET("/u/:token", UnsubscribePage)
	v1Authed := v1.Group("/")
	v1Authed.Use(RequireAuth())
	{
		v1Authed.GET("/auth/session", AuthSessionAPI)
	}

	// Public aliases (no /api/v1 prefix) for tracking and unsubscribe links.
	server.GET("/track/open/:id", TrackOpen)
	server.HEAD("/track/open/:id", TrackOpen)
	server.GET("/track/click/:id", TrackClick)
	server.HEAD("/track/click/:id", TrackClick)
	server.GET("/u/:token", UnsubscribePage)

	settings := server.Group("/")
	settings.Use(RequireAuth())
	{
		settings.POST("/impersonate/exit", ImpersonateExit)
		settings.GET("/settings", SettingsPage)
		settings.POST("/settings", UpdateSettings)
		settings.GET("/settings/billing", BillingPage)
		settings.POST("/settings/billing/checkout", BillingCheckout)
		settings.POST("/settings/billing/cancel", BillingCancel)
		settings.GET("/settings/gmail/connect", GmailConnect)
		settings.GET("/settings/gmail/callback", GmailCallback)
		settings.GET("/settings/smtp-check", SettingsSMTPCheck)

		settings.GET("/guides", GuidesIndex)
		settings.GET("/guides/getting-started", GuideGettingStarted)
		settings.POST("/guides/wizard/dismiss", GuideWizardDismiss)
		settings.POST("/guides/wizard/restart", GuideWizardRestart)
		settings.GET("/guides/gmail", GuideGmail)
		settings.GET("/guides/contacts", GuideContacts)
		settings.GET("/guides/templates", GuideTemplates)
		settings.GET("/guides/campaigns", GuideCampaigns)
		settings.GET("/guides/workflows", GuideWorkflows)
		settings.GET("/guides/outreach", GuideOutreach)
		settings.GET("/guides/mailboxes", GuideMailboxes)
		settings.GET("/guides/sends", GuideSends)
		settings.GET("/guides/interested", GuideInterested)
		settings.GET("/guides/analytics", GuideAnalytics)
	}

	authd := server.Group("/")
	authd.Use(RequireAuth(), RequireSubscription(), RequireMailboxSetup())
	{
		authd.GET("/", Dashboard)
		authd.GET("/test-pixel", TestTrackingPixel)

		authd.GET("/library", ListLibraryPage)
		authd.POST("/library/ops/move", LibraryOpsMove)
		authd.POST("/library/ops/copy", LibraryOpsCopy)
		authd.POST("/library/ops/rename", LibraryOpsRename)
		authd.POST("/library/ops/delete", LibraryOpsDelete)
		authd.POST("/library/ops/folders", LibraryOpsCreateFolder)
		authd.POST("/library/ops/sheets", LibraryOpsCreateSheet)
		authd.POST("/library/ops/workflows", LibraryOpsCreateWorkflow)
		authd.GET("/library/sheets/:id", LibrarySheetPage)
		authd.POST("/library/sheets/:id/cell", LibrarySheetSaveCell)
		authd.POST("/library/sheets/:id/paste", LibrarySheetPaste)
		authd.POST("/library/sheets/:id/rows", LibrarySheetAddRow)
		authd.POST("/library/sheets/:id/rows/delete", LibrarySheetDeleteRows)

		authd.GET("/templates", RedirectTemplatesToLibrary)
		authd.GET("/templates/new", NewTemplatePage)
		authd.POST("/templates/preview", PreviewTemplate)
		authd.POST("/templates/lint", TemplateLint)
		authd.POST("/templates/ai/rewrite", TemplateAIRewrite)
		authd.POST("/templates/ai/subject-alternatives", TemplateAISubjectAlternatives)
		authd.POST("/templates/ai/personalization-hint", TemplateAIPersonalizationHint)
		authd.POST("/templates/ai/tone-check", TemplateAIToneCheck)
		authd.POST("/templates/ai/starters", TemplateAIStarters)
		authd.POST("/templates/ai/soften-body", TemplateAISoftenBody)
		authd.POST("/templates/ai/jev-review", TemplateJevReview)
		authd.POST("/templates", CreateTemplate)
		authd.POST("/templates/ops/move", TemplateOpsMove)
		authd.POST("/templates/ops/copy", TemplateOpsCopy)
		authd.POST("/templates/ops/rename", TemplateOpsRename)
		authd.POST("/templates/ops/delete", TemplateOpsDelete)
		authd.POST("/templates/ops/folders", TemplateOpsCreateFolder)
		authd.POST("/templates/folders", CreateTemplateFolder)
		authd.POST("/templates/folders/:id/rename", RenameTemplateFolder)
		authd.POST("/templates/folders/:id/delete", DeleteTemplateFolder)
		authd.GET("/templates/:id/edit", EditTemplatePage)
		authd.POST("/templates/:id", UpdateTemplate)
		authd.POST("/templates/:id/delete", DeleteTemplate)

		authd.GET("/inbox", InboxPage)
		authd.GET("/inbox/compose", InboxComposePage)
		authd.POST("/inbox/compose", InboxComposeSend)
		authd.POST("/inbox/compose/verify", InboxComposeVerify)
		authd.GET("/inbox/threads/:contactId", InboxThreadPage)
		authd.GET("/inbox/threads/:contactId/pane", InboxThreadPane)
		authd.POST("/inbox/threads/:contactId/read", InboxMarkRead)
		authd.POST("/inbox/threads/:contactId/reply", InboxReplyWeb)

		authd.GET("/contacts", RedirectContactsToLibrary)
		authd.GET("/contacts/interested", InterestedContactsRedirect)
		authd.GET("/contacts/new", NewContactPage)
		authd.GET("/contacts/suppressions", ListSuppressionsPage)
		authd.POST("/contacts/suppressions", AddSuppressionWeb)
		authd.POST("/contacts/suppressions/:contact_id/remove", RemoveSuppressionWeb)
		authd.POST("/contacts/lists", CreateContactList)
		authd.POST("/contacts/lists/:id/rename", RenameContactList)
		authd.POST("/contacts/lists/:id/delete", DeleteContactList)
		authd.POST("/contacts/lists/:id/members", AddListMembers)
		authd.POST("/contacts/lists/:id/members/bulk", BulkListMembers)
		authd.POST("/contacts/lists/:id/members/:contact_id/remove", RemoveListMember)
		authd.POST("/contacts/lists/:id/members/:contact_id/delete", DeleteListMemberContact)
		authd.POST("/contacts/lists/:id/schema", SetContactListSchema)
		authd.POST("/contacts/lists/:id/split", SplitContactList)
		authd.POST("/contacts/lists/:id/save-matching", SaveMatchingList)
		authd.POST("/contacts/lists/:id/thin", ThinContactList)
		authd.POST("/contacts/lists/:id/verify", VerifyContactList)
		authd.GET("/contacts/lists/:id/variables", ListVariablesJSON)
		authd.GET("/contacts/lists/:id", ContactListDetailPage)
		authd.POST("/contacts/interested/bulk-add-list", InterestedBulkAddList)
		authd.POST("/contacts/interested/bulk-suppress", InterestedBulkSuppress)
		authd.POST("/contacts/interested/bulk-dismiss", InterestedBulkDismiss)
		authd.POST("/contacts/bulk-delete", BulkDeleteContacts)
		authd.POST("/contacts/bulk-add-list", BulkAddContactsToList)
		authd.POST("/contacts/bulk-add-matching-list", BulkAddMatchingContactsToList)
		authd.POST("/contacts/validate", ValidateContactsWeb)
		authd.POST("/contacts/paste", PasteContactsQuick)
		authd.POST("/contacts/paste/preview", PreviewContactsPaste)
		authd.GET("/contacts/paste", func(c *gin.Context) { c.Redirect(http.StatusFound, "/contacts?tab=import") })
		authd.GET("/contacts/upload/sample/:id", DownloadContactSample)
		authd.GET("/contacts/upload/sample", DownloadContactSample)
		authd.POST("/contacts/upload/preview", PreviewContactsUpload)
		authd.POST("/contacts/upload", UploadContacts)
		authd.GET("/contacts/:id/variables", ContactVariablesJSON)
		authd.GET("/contacts/:id/edit", EditContactPage)
		authd.GET("/contacts/:id/reply", ReplyContactPage)
		authd.GET("/contacts/:id", ContactDetailPage)
		authd.POST("/contacts/:id/lists", UpdateContactLists)
		authd.POST("/contacts/:id/reply", ReplyContactWeb)
		authd.POST("/contacts/:id/recover-reply", RecoverContactReplyWeb)
		authd.POST("/contacts/:id/messages/:messageId/sentiment", ContactMessageSentiment)
		authd.POST("/contacts", CreateContact)
		authd.POST("/contacts/:id", UpdateContact)
		authd.POST("/contacts/:id/delete", DeleteContact)

		authd.GET("/suppressions", RedirectSuppressions)
		authd.POST("/suppressions", AddSuppressionWeb)
		authd.POST("/suppressions/:contact_id/remove", RemoveSuppressionWeb)

		authd.GET("/workflows", RedirectWorkflowsToLibrary)
		authd.GET("/workflows/new", NewWorkflowPage)
		authd.POST("/workflows", CreateWorkflowWeb)
		authd.POST("/workflows/from-playbook", CreateWorkflowFromPlaybookWeb)
		authd.GET("/workflows/:id/archive-preview", WorkflowArchivePreviewJSON)
		authd.POST("/workflows/:id/archive", ArchiveWorkflowWeb)
		authd.POST("/workflows/:id/delete", ArchiveWorkflowWeb)
		authd.GET("/workflows/:id/edit", WorkflowBuilderPage)
		authd.GET("/workflows/:id/analytics", WorkflowAnalyticsPage)

		authd.GET("/campaigns", ListCampaignsPage)
		authd.GET("/campaigns/new", NewCampaignPage)
		authd.POST("/campaigns", CreateCampaign)
		authd.POST("/campaigns/:id/delete", DeleteCampaign)
		authd.POST("/campaigns/:id/schedule", ScheduleCampaign)
		authd.POST("/campaigns/:id/cancel-schedule", CancelCampaignSchedule)
		authd.POST("/campaigns/:id/local-send", UpdateCampaignLocalSend)
		authd.GET("/campaigns/:id/analytics", CampaignAnalyticsPage)
		authd.POST("/campaigns/:id/promote-winner", PromoteCampaignWinner)
		authd.GET("/campaigns/:id", CampaignDetailPage)
		authd.POST("/campaigns/:id/contacts", AddCampaignContacts)
		authd.POST("/campaigns/:id/contacts/remove", RemoveCampaignContacts)
		authd.POST("/campaigns/:id/contacts/remove-missing", RemoveCampaignContactsMissingVars)
		authd.POST("/campaigns/:id/add-list", AddCampaignList)
		authd.POST("/campaigns/:id/refresh-list", RefreshCampaignList)
		authd.POST("/campaigns/:id/paste", PasteCampaignContacts)
		authd.POST("/campaigns/:id/upload", UploadCampaignContacts)
		authd.GET("/campaigns/:id/sample", DownloadCampaignSample)
		authd.GET("/campaigns/:id/sop", DownloadCampaignSOP)
		authd.POST("/campaigns/:id/verify-contacts", VerifyCampaignContacts)
		authd.POST("/campaigns/:id/workflow-templates", SaveCampaignWorkflowTemplatesWeb)
		authd.POST("/campaigns/:id/sequence", SaveCampaignSequenceWeb)
		authd.POST("/campaigns/:id/sequence/recommended", ApplyRecommendedSequenceWeb)
		authd.POST("/campaigns/:id/reply-watchers", SaveCampaignReplyWatchersWeb)
		authd.POST("/campaigns/:id/mode", SaveCampaignMode)
		authd.POST("/campaigns/:id/templates", SaveCampaignTemplatesWeb)
		authd.POST("/campaigns/:id/hypothesis", SaveCampaignHypothesis)
		authd.POST("/campaigns/:id/temperature-rules", SaveCampaignTemperatureRules)
		authd.POST("/campaigns/:id/mailboxes", SaveCampaignMailboxes)
		authd.POST("/campaigns/:id/send", SendCampaign)
		authd.POST("/campaigns/:id/jev-review", CampaignJevReview)
		authd.POST("/campaigns/:id/test-workflow", TestCampaignWorkflowWeb)
		authd.POST("/campaigns/:id/stop", StopCampaign)
		authd.POST("/campaigns/:id/continue", ContinueCampaign)

		authd.GET("/sends", SendsPageRedirect)
		authd.GET("/sends/new", NewSendRedirect)
		authd.POST("/sends", InboxComposeSend)
		authd.POST("/sends/clear-cancelled", ClearCancelledSendsWeb)
		authd.POST("/sends/:id/delete", DeleteSendWeb)
		authd.GET("/sends/:id", SendDetailPage)
	}

	api := server.Group("/api/v1")
	api.Use(RequireAuth(), RequireSubscription(), RequireMailboxSetup())
	{
		api.POST("/template", SaveTemplate)
		api.POST("/contact", SaveContacts)
		api.POST("/send", Email_send)
		api.GET("/send-jobs", GetSendJobsAPI)
		api.GET("/import-jobs", ListImportJobsAPI)
		api.POST("/import-jobs/:id/dismiss", DismissImportJobAPI)
		api.GET("/smtp-check", OpsSMTPCheck)
		RegisterWorkflowAPI(api)
	}

	ops := server.Group("/api/v1/ops")
	ops.Use(RequireAuth(), RequireAdmin())
	{
		ops.GET("/queue", OpsQueue)
	}

	adminOps := server.Group("/ops")
	adminOps.Use(RequireAuth(), RequireAdmin(), RequireMailboxSetup())
	{
		adminOps.GET("/provisioning", OpsProvisioningPage)
		adminOps.POST("/provisioning/domains/:id/fulfill", OpsFulfillDomain)
		adminOps.POST("/provisioning/purchases/:id/fulfill", OpsFulfillPurchase)
		adminOps.POST("/provisioning/connect-domain", OpsAdminConnectDomain)
		adminOps.POST("/provisioning/import-domain", OpsAdminImportExistingDomain)
		adminOps.POST("/pilots", OpsCreatePilot)
		adminOps.POST("/impersonate", OpsImpersonate)
	}
}
