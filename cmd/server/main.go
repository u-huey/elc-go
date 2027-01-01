package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/zap"

	adsconversiondomain "github.com/u-huey/elc-go/internal/adsconversion/domain"
	adsconversioninfra "github.com/u-huey/elc-go/internal/adsconversion/infrastructure"
	attributedomain "github.com/u-huey/elc-go/internal/attribute/domain"
	attributeinfra "github.com/u-huey/elc-go/internal/attribute/infrastructure"
	attributepresentation "github.com/u-huey/elc-go/internal/attribute/presentation"
	authapplication "github.com/u-huey/elc-go/internal/auth/application"
	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	authinfra "github.com/u-huey/elc-go/internal/auth/infrastructure"
	authpresentation "github.com/u-huey/elc-go/internal/auth/presentation"
	branchinfra "github.com/u-huey/elc-go/internal/branch/infrastructure"
	branchpresentation "github.com/u-huey/elc-go/internal/branch/presentation"
	brandinfra "github.com/u-huey/elc-go/internal/brand/infrastructure"
	brandpresentation "github.com/u-huey/elc-go/internal/brand/presentation"
	categoryinfra "github.com/u-huey/elc-go/internal/category/infrastructure"
	categorypresentation "github.com/u-huey/elc-go/internal/category/presentation"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	contactinfra "github.com/u-huey/elc-go/internal/contact/infrastructure"
	contactpresentation "github.com/u-huey/elc-go/internal/contact/presentation"
	contentvarApplication "github.com/u-huey/elc-go/internal/contentvar/application"
	contentvarPresentation "github.com/u-huey/elc-go/internal/contentvar/presentation"
	eventinfra "github.com/u-huey/elc-go/internal/event/infrastructure"
	eventpresentation "github.com/u-huey/elc-go/internal/event/presentation"
	faqinfra "github.com/u-huey/elc-go/internal/faq/infrastructure"
	faqpresentation "github.com/u-huey/elc-go/internal/faq/presentation"
	groupinfra "github.com/u-huey/elc-go/internal/group/infrastructure"
	grouppresentation "github.com/u-huey/elc-go/internal/group/presentation"
	hppageinfra "github.com/u-huey/elc-go/internal/hp-page/infrastructure"
	hppagepresentation "github.com/u-huey/elc-go/internal/hp-page/presentation"
	inquiryapplication "github.com/u-huey/elc-go/internal/inquiry/application"
	inquiryinfra "github.com/u-huey/elc-go/internal/inquiry/infrastructure"
	inquirypresentation "github.com/u-huey/elc-go/internal/inquiry/presentation"
	mcppresentation "github.com/u-huey/elc-go/internal/mcp/presentation"
	newsinfra "github.com/u-huey/elc-go/internal/news/infrastructure"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
	oauthapplication "github.com/u-huey/elc-go/internal/oauth/application"
	oauthinfra "github.com/u-huey/elc-go/internal/oauth/infrastructure"
	oauthpresentation "github.com/u-huey/elc-go/internal/oauth/presentation"
	pageinfra "github.com/u-huey/elc-go/internal/page/infrastructure"
	pagepresentation "github.com/u-huey/elc-go/internal/page/presentation"
	"github.com/u-huey/elc-go/internal/platform/alert"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/platform/logger"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
	"github.com/u-huey/elc-go/internal/platform/zalobot"
	productApplication "github.com/u-huey/elc-go/internal/product/application"
	productDomain "github.com/u-huey/elc-go/internal/product/domain"
	productInfra "github.com/u-huey/elc-go/internal/product/infrastructure"
	productPresentation "github.com/u-huey/elc-go/internal/product/presentation"
	projecttypeinfra "github.com/u-huey/elc-go/internal/project-type/infrastructure"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	projectinfra "github.com/u-huey/elc-go/internal/project/infrastructure"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
	recentlyviewedinfra "github.com/u-huey/elc-go/internal/recently-viewed/infrastructure"
	recentlyviewedpresentation "github.com/u-huey/elc-go/internal/recently-viewed/presentation"
	redirectapplication "github.com/u-huey/elc-go/internal/redirect/application"
	redirectinfra "github.com/u-huey/elc-go/internal/redirect/infrastructure"
	redirectpresentation "github.com/u-huey/elc-go/internal/redirect/presentation"
	reviewapplication "github.com/u-huey/elc-go/internal/review/application"
	reviewinfra "github.com/u-huey/elc-go/internal/review/infrastructure"
	reviewpresentation "github.com/u-huey/elc-go/internal/review/presentation"
	searchapp "github.com/u-huey/elc-go/internal/search/application"
	searchinfra "github.com/u-huey/elc-go/internal/search/infrastructure"
	searchpresentation "github.com/u-huey/elc-go/internal/search/presentation"
	serviceinfra "github.com/u-huey/elc-go/internal/service/infrastructure"
	servicepresentation "github.com/u-huey/elc-go/internal/service/presentation"
	uploaddomain "github.com/u-huey/elc-go/internal/upload/domain"
	uploadinfra "github.com/u-huey/elc-go/internal/upload/infrastructure"
	uploadpresentation "github.com/u-huey/elc-go/internal/upload/presentation"
)

func main() {
	// Ignored on purpose: in production there is no .env file, real env vars
	// are set by Docker/the process manager instead — that's not an error.
	_ = godotenv.Load()

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	log, err := logger.New(env)
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	httpserver.SetLogger(log)

	ctx := context.Background()

	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	router := httpserver.New(log)
	httpserver.RegisterHealthRoutes(router, pool, log)

	authUserRepo := authinfra.NewPostgresUserRepository(pool)
	authTokenRepo := authinfra.NewPostgresVerificationTokenRepository(pool)
	authSessionRepo := authinfra.NewPostgresSessionRepository(pool)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET must be set")
	}
	accessTokenTTL := 15 * time.Minute
	tokenIssuer := authinfra.NewJWTTokenIssuer(jwtSecret, accessTokenTTL)

	// Google OAuth is optional at startup, same graceful-degrade rule as
	// SMTP below — an empty client ID/secret just makes every
	// /auth/google/login request fail at call time, magic-link sign-in still
	// works fully without it.
	googleClientID := os.Getenv("GOOGLE_CLIENT_ID")
	googleClientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	if googleClientID == "" || googleClientSecret == "" {
		log.Warn("GOOGLE_CLIENT_ID/GOOGLE_CLIENT_SECRET not set — Google sign-in will fail, magic-link sign-in still works")
	}
	googleAuth := authinfra.NewGoogleOAuthClient(googleClientID, googleClientSecret)

	// adminRoles is the only way a brand-new account is ever created above
	// RoleMember — checked once, at account-creation time, by
	// application.resolveOAuthUser. Promoting anyone else afterward is a
	// deliberate admin action via PATCH /admin/users/{id}, not config.
	//
	// Format: comma-separated "email:role" pairs, e.g.
	// "a@x.com:super_admin,b@x.com:admin,c@x.com:user". A bare email with no
	// ":role" defaults to admin. Unknown role names are logged and skipped
	// rather than silently granting the wrong access level.
	adminRoles := make(map[string]authdomain.Role)
	for _, entry := range strings.Split(os.Getenv("ADMIN_EMAILS"), ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		email, roleStr, hasRole := strings.Cut(entry, ":")
		email = strings.ToLower(strings.TrimSpace(email))
		if email == "" {
			continue
		}
		role := authdomain.RoleAdmin
		if hasRole {
			role = authdomain.Role(strings.ToLower(strings.TrimSpace(roleStr)))
			if !role.IsValid() || role == authdomain.RoleMember {
				log.Warn("ADMIN_EMAILS: skipping entry with unknown role", zap.String("email", email), zap.String("role", roleStr))
				continue
			}
		}
		adminRoles[email] = role
	}

	appBaseURL := os.Getenv("APP_BASE_URL")
	var emailSender authdomain.EmailSender
	var leadMailer inquiryapplication.Mailer // nil without SMTP: leads then go by chat only
	var alertMailer alert.TextMailer         // stays nil without SMTP: the email alert channel is then off
	if smtpHost := os.Getenv("SMTP_HOST"); smtpHost != "" {
		smtpSender := authinfra.NewSMTPEmailSender(
			smtpHost, os.Getenv("SMTP_PORT"), os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"),
			os.Getenv("SMTP_FROM"), appBaseURL,
		)
		emailSender, alertMailer, leadMailer = smtpSender, smtpSender, smtpSender
	} else {
		log.Warn("SMTP_HOST not set — magic-link emails will be logged instead of sent")
		emailSender = authinfra.NewLogEmailSender(log, appBaseURL)
	}

	// Who hears about an incident: the Zalo chat ids and every admin/super_admin above.
	roleNames := make(map[string]string, len(adminRoles))
	for email, role := range adminRoles {
		roleNames[email] = string(role)
	}
	// Zalo also goes to every active admin who linked their own Zalo (read at send time, so a
	// demoted admin stops at once).
	alertCfg := alert.ConfigFromEnv(os.Getenv, roleNames, authdomain.CanReceiveAlerts)
	zaloLinkRepo := authinfra.NewPostgresZaloLinkRepository(pool)
	alertCfg.ZaloLinked = zaloLinkRepo.ZaloRecipients
	alertCfg.EmailLinked = zaloLinkRepo.AlertEmails
	alerts := alert.Build(alertCfg, alertMailer, log)
	startedAt := time.Now()

	authHandler := authpresentation.NewAuthHandler(
		authUserRepo, authTokenRepo, authSessionRepo, googleAuth, tokenIssuer, emailSender, adminRoles,
		accessTokenTTL, env == "production",
	)
	authpresentation.RegisterRoutes(router, authHandler, tokenIssuer)

	changeService := changesapplication.NewService(changesinfra.NewStore(pool), approvers{authUserRepo})
	changespresentation.RegisterRoutes(router, changespresentation.NewHandler(changeService), tokenIssuer)

	// Staff link their own Zalo to the alert bot. Without ZALO_BOT_TOKEN the routes answer 503
	// and alerts still go out by email. The client has no Timeout on purpose: getUpdates waits
	// several seconds, and each call is bounded by its context instead.
	var zaloLinks authpresentation.ZaloLinks // stays a nil interface when Zalo is off
	if zaloToken := strings.TrimSpace(os.Getenv("ZALO_BOT_TOKEN")); zaloToken != "" {
		zaloBot := authinfra.NewZaloBot(zalobot.New(alert.ZaloAPIBase, zaloToken, &http.Client{}))
		zaloLinks = authapplication.NewZaloLinkService(zaloBot, zaloLinkRepo, log)
	}
	authpresentation.RegisterZaloRoutes(router, authpresentation.NewZaloHandler(zaloLinks, os.Getenv("ZALO_BOT_USERNAME")), tokenIssuer)
	// Who an alert goes to and why, read from the same lists the channels send to (elc-go#124).
	alertDirectory := alert.NewDirectory(alertCfg, alertMailer != nil, func(ctx context.Context) (map[string]string, error) {
		staff, err := zaloLinkRepo.LeadStaff(ctx)
		if err != nil {
			return nil, err
		}
		byChat := make(map[string]string, len(staff))
		for _, st := range staff {
			if st.ChatID != "" {
				byChat[st.ChatID] = st.Name
			}
		}
		return byChat, nil
	}).WithSelf(func(ctx context.Context, userID string) (alert.Self, error) {
		email, chat, err := zaloLinkRepo.Identity(ctx, userID)
		return alert.Self{Email: email, ChatID: chat}, err
	})
	alert.RegisterDirectoryRoutes(router, alert.NewDirectoryHandler(alertDirectory), tokenIssuer, authdomain.CanReceiveAlerts)

	contactRepo := contactinfra.NewPostgresContactRepository(pool)
	contactHandler := contactpresentation.NewContactHandler(contactRepo, changeService)
	changeService.Register(contactpresentation.ContactEntity, contactpresentation.ContactChanges{Repo: contactpresentation.NewContactStore})
	contactpresentation.RegisterRoutes(router, contactHandler, tokenIssuer)

	// Constructed here (rather than down by uploadHandler below) because
	// InquiryHandler also needs it — for the public POST /inquiries/uploads
	// attachment endpoint — not just the admin upload module.
	var uploader uploaddomain.Uploader
	if r2AccountID := os.Getenv("R2_ACCOUNT_ID"); r2AccountID != "" {
		uploader = uploadinfra.NewR2Uploader(
			r2AccountID, os.Getenv("R2_ACCESS_KEY_ID"), os.Getenv("R2_SECRET_ACCESS_KEY"),
			os.Getenv("R2_BUCKET_NAME"), os.Getenv("R2_PUBLIC_URL"),
		)
	} else {
		log.Warn("R2_ACCOUNT_ID not set — image uploads will fail until R2 is configured")
		uploader = uploadinfra.NewNoopUploader()
	}

	var adsNotifier adsconversiondomain.Notifier
	if measurementID := os.Getenv("GA4_MEASUREMENT_ID"); measurementID != "" && os.Getenv("GA4_API_SECRET") != "" {
		adsNotifier = adsconversioninfra.NewMeasurementProtocolClient(measurementID, os.Getenv("GA4_API_SECRET"))
	} else {
		log.Warn("GA4_MEASUREMENT_ID/GA4_API_SECRET not set — marking a lead converted will not push close_convert_lead to GA4/Ads")
		adsNotifier = adsconversioninfra.NewNoopNotifier()
	}

	inquiryRepo := inquiryinfra.NewPostgresInquiryRepository(pool)
	// New form leads are announced to every active staff member who linked Zalo (wider than the
	// alerts, elc-go#108): Zalo first, admin email as the fallback (elc-go#55).
	var leadChat inquiryapplication.StaffChat // stays a nil interface without a bot
	if alertCfg.ZaloToken != "" {
		leadChat = zaloStaffChat{
			to:  alert.Union(alertCfg.ZaloChatIDs, zaloLinkRepo.ZaloLeadRecipients, log),
			bot: zalobot.New(alert.ZaloAPIBase, alertCfg.ZaloToken, &http.Client{}),
		}
	}
	notifyCtx, stopNotify := context.WithCancel(context.Background())
	defer stopNotify()
	notifyDone := make(chan struct{})
	go func() {
		defer close(notifyDone)
		inquiryapplication.NewInquiryNotifier(inquiryRepo, leadChat, leadMailer, alertCfg.EmailTo, appBaseURL, log).
			Escalate(leadStaff{zaloLinkRepo}, alerts).
			Run(notifyCtx, 15*time.Second)
	}()
	// Customer files (drawings, site photos) live in a PRIVATE bucket, separate from the
	// public image bucket above: no public URL, staff read them through signed links.
	var fileStore uploaddomain.FileStore
	privateBucket := os.Getenv("R2_PRIVATE_BUCKET_NAME")
	privateEndpoint := os.Getenv("R2_PRIVATE_ENDPOINT") // empty in production; a local MinIO in tests
	if privateBucket != "" && (os.Getenv("R2_ACCOUNT_ID") != "" || privateEndpoint != "") {
		store := uploadinfra.NewR2FileStore(
			os.Getenv("R2_ACCOUNT_ID"), os.Getenv("R2_PRIVATE_ACCESS_KEY_ID"), os.Getenv("R2_PRIVATE_SECRET_ACCESS_KEY"),
			privateBucket, privateEndpoint,
		)
		fileStore = store
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := uploadinfra.SelfTestFileStore(ctx, store); err != nil {
				log.Error("private file store self-test FAILED: customer file uploads will not work", zap.String("bucket", privateBucket), zap.Error(err))
				return
			}
			log.Info("private file store self-test passed", zap.String("bucket", privateBucket))
		}()
	} else {
		log.Warn("R2_PRIVATE_BUCKET_NAME not set — customer file uploads will fail until the private bucket is configured")
		fileStore = uploadinfra.NewNoopFileStore()
	}

	inquiryHandler := inquirypresentation.NewInquiryHandler(inquiryRepo, uploader, fileStore, adsNotifier, log)
	inquirypresentation.RegisterRoutes(router, inquiryHandler, tokenIssuer)

	reviewRepo := reviewinfra.NewPostgresReviewRepository(pool)
	reviewHandler := reviewpresentation.NewReviewHandler(reviewRepo)
	// A new review is told to the admins who linked their own Zalo (elc-go#56). Without a bot
	// token there is nobody to tell and reviews work as before.
	if alertCfg.ZaloToken != "" {
		reviewHandler.WithNotifier(reviewapplication.NewReviewNotifier(zaloStaffChat{
			to:  zaloLinkRepo.ZaloRecipients,
			bot: zalobot.New(alert.ZaloAPIBase, alertCfg.ZaloToken, &http.Client{}),
		}.plain(), log))
	}
	reviewpresentation.RegisterRoutes(router, reviewHandler, tokenIssuer)

	faqRepo := faqinfra.NewPostgresFAQRepository(pool)
	faqHandler := faqpresentation.NewFAQHandler(faqRepo, changeService)
	changeService.Register(faqpresentation.FAQEntity, faqpresentation.FAQChanges{Repo: faqpresentation.NewFAQStore})
	changeService.Register(faqpresentation.FAQOrderEntity, faqpresentation.FAQOrderChanges{Repo: faqpresentation.NewFAQStore})
	faqpresentation.RegisterRoutes(router, faqHandler, tokenIssuer)

	redirectRepo := redirectinfra.NewPostgresRepository(pool)
	changeService.Register(redirectpresentation.ReleaseEntity, redirectpresentation.ReleaseChanges{Repo: redirectpresentation.NewReleaseStore})
	changeService.Register(redirectpresentation.URLDecisionEntity, redirectpresentation.URLDecisionChanges{Repo: redirectpresentation.NewURLStore})
	redirectHandler := redirectpresentation.NewHandler(redirectRepo, changeService)
	redirectpresentation.RegisterRoutes(router, redirectHandler, tokenIssuer)
	redirectpresentation.RegisterURLRoutes(router, redirectpresentation.NewURLHandler(redirectRepo, changeService), tokenIssuer)
	redirectpresentation.RegisterSitemapRoutes(router, redirectpresentation.NewSitemapHandler(redirectRepo))

	// Public header search: published products, projects, services, news, branches, pages and categories,
	// each with the path from the urls ledger. A kind that errors is skipped.
	searchpresentation.RegisterRoutes(router, searchpresentation.NewHandler(searchapp.New(log,
		searchinfra.NewProductFinder(pool),
		searchinfra.NewProjectFinder(pool),
		searchinfra.NewServiceFinder(pool),
		searchinfra.NewNewsFinder(pool),
		searchinfra.NewBranchFinder(pool),
		searchinfra.NewPageFinder(pool),
		searchinfra.NewCategoryFinder(pool),
	)))
	redirectpresentation.RegisterLiveEntityRoutes(router, redirectpresentation.NewLiveEntityHandler(redirectRepo))
	routingFeed := redirectapplication.NewRoutingFeed(redirectRepo, redirectinfra.NewListener(os.Getenv("DATABASE_URL")),
		2*time.Second, func(err error) { log.Warn("routing feed", zap.Error(err)) })
	routingCtx, stopRouting := context.WithCancel(context.Background())
	defer stopRouting()
	// Nobody listening, somebody holding an old table, or the table unreadable for a minute: tell people.
	routingFeed.WatchHealth(routingCtx, time.Minute, func(key string, down bool, _ string) {
		alerts.Report(routingCtx, key, down, redirectapplication.HealthText(key, down, time.Since(startedAt)))
	})
	go routingFeed.Run(routingCtx)
	redirectpresentation.RegisterRoutingRoutes(router, routingFeed, 10*time.Second, 10*time.Second)

	eventRepo := eventinfra.NewPostgresEventRepository(pool)
	eventHandler := eventpresentation.NewEventHandler(eventRepo)
	eventpresentation.RegisterRoutes(router, eventHandler)
	eventpresentation.RegisterSearchTermRoutes(router, eventHandler, tokenIssuer)

	topiclabel.RegisterRoutes(router, pool)

	brandRepo := brandinfra.NewPostgresBrandRepository(pool)
	brandHandler := brandpresentation.NewBrandHandler(brandRepo, changeService)
	brandpresentation.RegisterRoutes(router, brandHandler, tokenIssuer)
	changeService.Register(brandpresentation.BrandEntity, brandpresentation.BrandChanges{Repo: brandpresentation.NewBrandStore})

	hpPageRepo := hppageinfra.NewPostgresHpPageRepository(pool)
	hpPageHandler := hppagepresentation.NewHpPageHandler(hpPageRepo, changeService)
	changeService.Register(hppagepresentation.HpPageEntity, hppagepresentation.HpPageChanges{Repo: hppagepresentation.NewHpPageStore})
	hppagepresentation.RegisterRoutes(router, hpPageHandler, tokenIssuer)

	attributeDefinitionRepo := attributeinfra.NewPostgresAttributeDefinitionRepository(pool)
	attributeDefinitionHandler := attributepresentation.NewAttributeDefinitionHandler(attributeDefinitionRepo, changeService)
	attributepresentation.RegisterRoutes(router, attributeDefinitionHandler, tokenIssuer)
	changeService.Register(attributepresentation.AttributeEntity, attributepresentation.AttributeChanges{Repo: attributepresentation.NewAttributeStore})

	productRepo := productInfra.NewPostgresProductRepository(pool)
	productHandler := productPresentation.NewProductHandler(productRepo, changeService)
	productPresentation.RegisterRoutes(router, productHandler, tokenIssuer)
	changeService.Register(productApplication.ProductEntity, productPresentation.ProductChanges{
		Repo: func(q db.Querier) productDomain.ProductRepository {
			return productInfra.NewPostgresProductRepository(q)
		},
		Attributes: func(q db.Querier) attributedomain.AttributeDefinitionRepository {
			return attributeinfra.NewPostgresAttributeDefinitionRepository(q)
		},
	})

	// secureCookies gates the recently-viewed visitor_id cookie's
	// Secure flag — same production-only rule as
	// auth's refresh_token cookie above.
	secureCookies := env == "production"

	productLineRepo := productInfra.NewPostgresProductLineRepository(pool)
	productLineHandler := productPresentation.NewProductLineHandler(productLineRepo, changeService)
	changeService.Register(productApplication.ProductLineEntity, productApplication.ProductLineChanges{Repo: func(q db.Querier) productDomain.ProductLineRepository {
		return productInfra.NewPostgresProductLineRepository(q)
	}})
	productPresentation.RegisterProductLineRoutes(router, productLineHandler, tokenIssuer)

	catalogPageRepo := productInfra.NewPostgresCatalogPageRepository(pool)
	catalogPageHandler := productPresentation.NewCatalogPageHandler(catalogPageRepo, changeService)
	changeService.Register(productPresentation.CatalogPageEntity, productPresentation.CatalogPageChanges{Repo: productPresentation.NewCatalogPageStore})
	productPresentation.RegisterCatalogPageRoutes(router, catalogPageHandler, tokenIssuer)

	recentlyViewedRepo := recentlyviewedinfra.NewPostgresRecentlyViewedRepository(pool)
	recentlyViewedHandler := recentlyviewedpresentation.NewRecentlyViewedHandler(recentlyViewedRepo)
	recentlyviewedpresentation.RegisterRoutes(router, recentlyViewedHandler, secureCookies)

	branchRepo := branchinfra.NewPostgresBranchRepository(pool)
	branchHandler := branchpresentation.NewBranchHandler(branchRepo, changeService)
	changeService.Register(branchpresentation.BranchEntity, branchpresentation.BranchChanges{Repo: branchpresentation.NewBranchStore})
	branchpresentation.RegisterRoutes(router, branchHandler, tokenIssuer)

	serviceRepo := serviceinfra.NewPostgresServiceRepository(pool)
	serviceHandler := servicepresentation.NewServiceHandler(serviceRepo, changeService)
	changeService.Register(servicepresentation.ServiceEntity, servicepresentation.ServiceChanges{Repo: servicepresentation.NewServiceStore})
	servicepresentation.RegisterRoutes(router, serviceHandler, tokenIssuer)

	groupRepo := groupinfra.NewPostgresGroupRepository(pool)
	groupHandler := grouppresentation.NewGroupHandler(groupRepo, changeService)
	grouppresentation.RegisterRoutes(router, groupHandler, tokenIssuer)
	changeService.Register(grouppresentation.GroupEntity, grouppresentation.GroupChanges{Repo: grouppresentation.NewGroupStore})

	categoryRepo := categoryinfra.NewPostgresCategoryRepository(pool)
	categoryHandler := categorypresentation.NewCategoryHandler(categoryRepo, changeService)
	categorypresentation.RegisterRoutes(router, categoryHandler, tokenIssuer)
	changeService.Register(categorypresentation.CategoryEntity, categorypresentation.CategoryChanges{Repo: categorypresentation.NewCategoryStore})

	contentVarResolver := contentvarApplication.NewResolver(productRepo, categoryRepo, groupRepo, brandRepo)
	contentVarHandler := contentvarPresentation.NewContentVarHandler(contentVarResolver)
	contentvarPresentation.RegisterRoutes(router, contentVarHandler)

	pageRepo := pageinfra.NewPostgresPageRepository(pool)
	pageHandler := pagepresentation.NewPageHandler(pageRepo, changeService)
	changeService.Register(pagepresentation.PageEntity, pagepresentation.PageChanges{Repo: pagepresentation.NewPageStore})
	pagepresentation.RegisterRoutes(router, pageHandler, tokenIssuer)

	projectRepo := projectinfra.NewPostgresProjectRepository(pool)
	projectHandler := projectpresentation.NewProjectHandler(projectRepo, changeService)
	changeService.Register(projectpresentation.ProjectEntity, projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore})
	projectpresentation.RegisterRoutes(router, projectHandler, tokenIssuer)

	projectTypeRepo := projecttypeinfra.NewPostgresProjectTypeRepository(pool)
	changeService.Register(projecttypepresentation.ProjectTypeEntity, projecttypepresentation.ProjectTypeChanges{Repo: projecttypepresentation.NewProjectTypeStore})
	projectTypeHandler := projecttypepresentation.NewProjectTypeHandler(projectTypeRepo, changeService)
	projecttypepresentation.RegisterRoutes(router, projectTypeHandler, tokenIssuer)

	newsRepo := newsinfra.NewPostgresNewsRepository(pool)
	newsHandler := newspresentation.NewNewsHandler(newsRepo, changeService)
	changeService.Register(newspresentation.NewsEntity, newspresentation.NewsChanges{Repo: newspresentation.NewNewsStore})
	newspresentation.RegisterRoutes(router, newsHandler, tokenIssuer)

	uploadHandler := uploadpresentation.NewUploadHandler(uploader, uploadinfra.NewImageCropper(), fileStore)
	uploadpresentation.RegisterRoutes(router, uploadHandler, tokenIssuer)

	oauthRepo := oauthinfra.NewRepository(pool)
	purgeCtx, stopPurge := context.WithCancel(context.Background())
	defer stopPurge()
	go oauthapplication.RunPurge(purgeCtx, oauthRepo, time.Hour, func(err error) { log.Warn("oauth purge", zap.Error(err)) })
	connections := oauthapplication.NewConnections(oauthRepo)
	oauthpresentation.RegisterConnectionRoutes(router, oauthpresentation.NewConnectionHandler(connections), tokenIssuer)
	mcpConfig, mcpEnabled, err := oauthapplication.ConfigFromEnv(os.Getenv)
	if err != nil {
		log.Error("MCP stays off", zap.Error(err))
	}
	if mcpEnabled {
		oauthClients := oauthapplication.NewClients(oauthRepo, oauthinfra.NewDocumentCache(oauthinfra.NewDocumentFetcher()))
		authorize := oauthapplication.NewAuthorize(mcpConfig, oauthClients, oauthRepo)
		consent := oauthapplication.NewConsent(mcpConfig, oauthRepo)
		oauthpresentation.RegisterRoutes(router, oauthpresentation.NewHandler(mcpConfig, oauthClients, authorize, oauthapplication.NewTokens(oauthRepo)))
		oauthpresentation.RegisterConsentRoutes(router, oauthpresentation.NewConsentHandler(consent), tokenIssuer)
		mcpAccess := oauthapplication.NewService(oauthinfra.NewRepository(pool))
		mcpTools := append(mcppresentation.Tools(pool, changeService),
			mcppresentation.WriteTools(pool, changeService, mcpConfig.AppURL, os.Getenv("R2_PUBLIC_URL"))...)
		router.Method(http.MethodPost, "/mcp", mcppresentation.NewHandler(mcpAccess, mcpConfig, mcpTools, log))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Only ReadHeaderTimeout and IdleTimeout, on purpose: ReadTimeout would cut
	// off slow 10MB image uploads and WriteTimeout would kill slow large
	// responses mid-stream. ReadHeaderTimeout still stops a client from holding a
	// connection open by dribbling headers forever.
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Open routing streams never end on their own; Shutdown would wait out its timeout.
	server.RegisterOnShutdown(routingFeed.Close)

	// ListenAndServe blocks, so it runs in its own goroutine — otherwise the
	// signal-handling code below would never get a chance to run.
	go func() {
		log.Info("server starting", zap.String("port", port))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server failed", zap.Error(err))
		}
	}()

	// Block the main goroutine until the OS sends SIGINT (Ctrl+C) or SIGTERM
	// (what `docker stop` sends) — this is what makes shutdown graceful
	// instead of the process being killed mid-request.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("server shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))
	}
	// Let a lead being announced finish and be written down, so it is not sent again after restart.
	stopNotify()
	select {
	case <-notifyDone:
	case <-shutdownCtx.Done():
	}
	// Alerts still being sent in the background must not be cut off by the exit. Own budget:
	// Shutdown above may have used up shutdownCtx.
	if !alerts.WaitTimeout(alertDrainTimeout) {
		log.Warn("alerts still sending at exit, giving up", zap.Duration("after", alertDrainTimeout))
	}
}

// alertDrainTimeout bounds how long shutdown waits for in-flight alerts (#77).
const alertDrainTimeout = 5 * time.Second

type approvers struct {
	users authdomain.UserRepository
}

func (a approvers) CanApprove(ctx context.Context, userID string) (bool, error) {
	user, err := a.users.GetByID(ctx, userID)
	if err != nil || user == nil {
		return false, err
	}
	return user.CanApprove(), nil
}

// leadStaff hands the auth accounts to the lead notifier.
type leadStaff struct {
	repo *authinfra.PostgresZaloLinkRepository
}

func (l leadStaff) Staff(ctx context.Context) ([]inquiryapplication.Staff, error) {
	accounts, err := l.repo.LeadStaff(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]inquiryapplication.Staff, len(accounts))
	for i, a := range accounts {
		out[i] = inquiryapplication.Staff(a)
	}
	return out, nil
}

// zaloStaffChat sends lead notifications through the alert bot.
type zaloStaffChat struct {
	to  alert.Recipients
	bot *zalobot.Client
}

func (z zaloStaffChat) Recipients(ctx context.Context) ([]string, error) { return z.to(ctx) }

// plain adapts the chat to the plain-text sends of the review notice.
func (z zaloStaffChat) plain() plainChat { return plainChat{z} }

type plainChat struct{ z zaloStaffChat }

func (p plainChat) Recipients(ctx context.Context) ([]string, error) { return p.z.Recipients(ctx) }
func (p plainChat) Send(ctx context.Context, chatID, text string) error {
	return p.z.bot.SendMessage(ctx, chatID, text)
}

func (z zaloStaffChat) Send(ctx context.Context, chatID string, msg zalobot.Rich) error {
	return z.bot.SendRich(ctx, chatID, msg)
}
