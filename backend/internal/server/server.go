package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"anttrader/internal/app"
	"anttrader/internal/config"
	connectsvc "anttrader/internal/connect"
	"anttrader/internal/interceptor"
	"anttrader/internal/repository"
	researchrepo "anttrader/internal/research/repository"
	researchsvc "anttrader/internal/research/service"
	researchtransport "anttrader/internal/research/transport/connect"
	"anttrader/internal/service"
	connecttransport "anttrader/internal/transport/connect"
	"anttrader/internal/transport/rest"
)

type Server struct {
	cfg        *config.Config
	httpServer *http.Server
	container  *app.Container
	streamSvc  *connectsvc.StreamService
	lifecycle  *app.Lifecycle
}

func newExecutionGateway(tradingSvc *service.TradingService, accountRepo *repository.AccountRepository, logSvc *service.LogService, redisClient *redis.Client) (*service.EngineSelector, *service.ExecutionGateway) {
	engineSelector := service.NewEngineSelector(tradingSvc, service.NewTickBacktestEngine(service.BacktestCostConfig{}))
	var execStore service.ExecutionIdempotencyStore
	if redisClient != nil {
		execStore = service.NewRedisExecutionIdempotencyStore(redisClient)
	}
	execGateway := service.NewExecutionGateway(engineSelector, accountRepo, nil, logSvc, execStore)
	return engineSelector, execGateway
}

func New(cfg *config.Config) (*Server, error) {
	c, err := app.NewContainer(cfg)
	if err != nil {
		return nil, err
	}
	if os.Getenv("ANTRADER_SEED_DEFAULT_STRATEGY_TEMPLATES") == "true" {
		seedDefaultStrategyTemplates(context.Background(), c.SQLXDB, c.TemplateRepo)
	}

	s := &Server{
		cfg:       cfg,
		container: c,
		lifecycle: app.NewLifecycle(cfg, c),
	}
	return s, nil
}
func (s *Server) Start() error {
	if s.lifecycle != nil {
		s.lifecycle.Start(context.Background())
	}

	connectHandler := s.setupConnectHandlers()
	addr := fmt.Sprintf("0.0.0.0:%d", s.cfg.Server.HTTPPort)

	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      h2c.NewHandler(connectHandler, &http2.Server{}),
		ReadTimeout:  s.cfg.Server.ReadTimeout,
		WriteTimeout: 0,
		IdleTimeout:  0,
	}

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}
	return nil
}

// setupConnectHandlers configures the HTTP mux for connect-rpc and health.
func (s *Server) setupConnectHandlers() http.Handler {
	c := s.container
	mux := http.NewServeMux()

	rest.RegisterHealth(mux)

	authConnect := connectsvc.NewAuthService(c.UserRepo, s.cfg.JWT.Secret)
	streamConnect := connectsvc.NewStreamService(c.AccountRepo, c.TradeRecordRepo, c.AnalyticsRepo, c.ConnMgr, &s.cfg.MT4, &s.cfg.MT5)
	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		instanceID = uuid.New().String()
	}
	streamConnect.SetSessionLeader(c.RedisClient, instanceID)
	s.streamSvc = streamConnect
	accountConnect := connectsvc.NewAccountService(c.AccountRepo, c.ConnMgr, c.BrokerSvc, streamConnect, c.AccountSvc)
	tradingConnect := connectsvc.NewTradingService(c.AccountRepo, c.TradingSvc, c.ConnMgr, c.LogSvc, streamConnect)
	marketConnect := connectsvc.NewMarketService(c.AccountRepo, c.MarketSvc, c.KlineSvc)
	strategyConnect := connectsvc.NewStrategyService(nil, c.ScheduleSvc, c.TemplateSvc, c.PythonSvc, c.LogSvc)
	convRepo := repository.NewAIConversationRepository(c.SQLXDB)
	wfRepo := repository.NewAIWorkflowRepository(c.SQLXDB)
	aiConnect := connectsvc.NewAIService(c.ReportSvc, c.AICfgSvc, c.AIAgentSvc, c.AIManager, convRepo, wfRepo, c.PythonSvc)
	adminConnect := connectsvc.NewAdminService(c.AdminSvc)
	analyticsConnect := connectsvc.NewAnalyticsService(c.AnalyticsSvc)
	pythonConnect := connectsvc.NewPythonStrategyService(c.PythonSvc, c.KlineSvc, c.DynamicConfigSvc, c.BacktestDataset, c.TickDataset, c.BacktestRunSvc, streamConnect)
	datasetConnect := connectsvc.NewBacktestDatasetService(c.BacktestDataset, c.KlineSvc, c.DynamicConfigSvc)
	backtestTradesConnect := connectsvc.NewBacktestTradesService(c.BacktestRunSvc)
	debateV2Connect := connectsvc.NewDebateV2Service(c.DebateV2Svc)
	debateV2StreamConnect := connectsvc.NewDebateV2StreamService(c.DebateV2Svc)
	aiPrimaryConnect := connectsvc.NewAIPrimaryService(c.AICfgSvc)
	codeAssistConnect := connectsvc.NewCodeAssistService(c.AICodeAssist, c.PythonSvc)
	logConnect := connectsvc.NewLogService(c.LogSvc)
	scheduleHealthConnect := connectsvc.NewScheduleHealthService(c.LogSvc, c.DynamicConfigSvc, repository.NewMarketRegimeRepository(c.SQLXDB))
	autoTradingConnect := connectsvc.NewAutoTradingService(c.AutoTradingSvc, c.ScheduleSvc)
	systemAIConnect := connectsvc.NewSystemAIService(c.SystemAISvc)
	objectiveScoreConnect := connectsvc.NewObjectiveScoreService(c.PythonSvc)
	indicatorCatalogConnect := connectsvc.NewIndicatorCatalogService()
	economicDataConnect := connectsvc.NewEconomicDataService(c.EconCalendarSvc)
	agentRepo := repository.NewAgentRepository(c.SQLXDB)
	agentConnect := connectsvc.NewAgentTokenService(agentRepo)
	jobConnect := connectsvc.NewJobService(repository.NewJobRepository(c.SQLXDB))
	strategyExperimentConnect := connectsvc.NewStrategyExperimentService(repository.NewStrategyExperimentRepository(c.SQLXDB), repository.NewJobRepository(c.SQLXDB), c.TemplateSvc)
	strategyAssetConnect := connectsvc.NewStrategyAssetService(repository.NewStrategyAssetRepository(c.SQLXDB), c.TemplateSvc)
	marketRegimeConnect := connectsvc.NewMarketRegimeService(repository.NewMarketRegimeRepository(c.SQLXDB), repository.NewMarketRegimeModelRepository(c.SQLXDB), repository.NewMarketRegimeModelAuditRepository(c.SQLXDB), c.KlineSvc, c.AICfgSvc)
	klineCacheConnect := connectsvc.NewKlineCacheService(c.KlineCacheSvc)
	onboardingConnect := connectsvc.NewOnboardingService(repository.NewOnboardingRepository(c.SQLXDB))
	strategyIdeConnect := connectsvc.NewStrategyIdeService(c.AccountRepo, c.PythonSvc, c.KlineSvc, c.TemplateSvc)
	indicatorComposerConnect := connectsvc.NewIndicatorComposerService(repository.NewIndicatorPackageRepository(c.SQLXDB), c.KlineSvc)

	// ── Research platform handlers ──
	rdsRepo := researchrepo.NewResearchDatasetRepository(c.SQLXDB)
	ruRepo := researchrepo.NewResearchUniverseRepository(c.SQLXDB)
	rfRepo := researchrepo.NewResearchFactorRepository(c.SQLXDB)
	rhRepo := researchrepo.NewResearchHypothesisRepository(c.SQLXDB)
	rhTraceRepo := researchrepo.NewResearchHypothesisAITraceRepository(c.SQLXDB)
	rhConvRepo := researchrepo.NewResearchHypothesisAIConversationRepository(c.SQLXDB)
	klineAdapter := &researchKlineAdapter{svc: c.KlineSvc}
	dbSrc := researchsvc.NewDBSource(klineAdapter)
	mtSrc := researchsvc.NewMTGatewaySource(klineAdapter)
	mds := researchsvc.NewMarketDataService(dbSrc, mtSrc)
	diagRepo := researchrepo.NewBuildDiagnosticsRepository(c.SQLXDB)
	dsSvc := researchsvc.NewDatasetBuilder(rdsRepo, ruRepo, diagRepo, mds, klineAdapter,
		&researchAccountAdapter{repo: c.AccountRepo})
	uvSvc := researchsvc.NewUniverseService(ruRepo)
	hypSvc := researchsvc.NewHypothesisService(rhRepo, rhTraceRepo, rhConvRepo, c.AIManager, c.AICfgSvc)
	facReg := researchsvc.NewFactorRegistry(rfRepo)
	rfTraceRepo := researchrepo.NewFactorAITraceRepository(c.SQLXDB)
	rfConvRepo := researchrepo.NewFactorAIConversationRepository(c.SQLXDB)
	facReg.SetTraceRepo(rfTraceRepo)
	facAISvc := researchsvc.NewFactorAIService(rfConvRepo, rfTraceRepo, c.AIManager, c.AICfgSvc)
	rsRepo := researchrepo.NewResearchSignalRepository(c.SQLXDB)
	sigReg := researchsvc.NewSignalRegistry(rsRepo)
	modReg := researchsvc.NewModelRegistry()
	al := researchsvc.NewAuditLog()
	robSvc := researchsvc.NewRobustnessService(al)
	linSvc := researchsvc.NewLineageService()
	ptb := researchsvc.NewPaperTradingBridge()
	ctxAsm := researchsvc.NewContextAssembler(facReg, sigReg, modReg)
	_ = facReg.RegisterBuiltinFactors(context.Background(), uuid.Nil)

	authInterceptor := interceptor.NewAuthInterceptor(s.cfg.JWT.Secret, c.APIKeySvc, agentRepo)
	agentAuditInterceptor := &interceptor.AgentAuditInterceptor{Repo: agentRepo}
	agentRateLimiter := interceptor.NewAgentRateLimiter()
	featureInterceptor := interceptor.NewFeatureGateInterceptor()
	registerDebateV2AdvanceSSE(mux, authInterceptor, c.DebateV2Svc)
	registerDebateV2ChatSSE(mux, authInterceptor, c.DebateV2Svc)
	registerFactorAIAssistSSE(mux, authInterceptor, facAISvc)

	connecttransport.Register(mux, connecttransport.Services{
		Auth:                 authConnect,
		Account:              accountConnect,
		Trading:              tradingConnect,
		Market:               marketConnect,
		Stream:               streamConnect,
		Strategy:             strategyConnect,
		AI:                   aiConnect,
		AdminUser:            adminConnect,
		AdminAccount:         adminConnect,
		AdminTrading:         adminConnect,
		AdminConfig:          adminConnect,
		AdminLog:             adminConnect,
		AdminSystem:          adminConnect,
		Analytics:            analyticsConnect,
		PythonStrategy:       pythonConnect,
		BacktestDataset:      datasetConnect,
		BacktestTrades:       backtestTradesConnect,
		DebateV2:             debateV2Connect,
		DebateV2Stream:       debateV2StreamConnect,
		AIPrimary:            aiPrimaryConnect,
		CodeAssist:           codeAssistConnect,
		AutoTrading:          autoTradingConnect,
		Log:                  logConnect,
		ScheduleHealth:       scheduleHealthConnect,
		SystemAI:             systemAIConnect,
		ObjectiveScore:       objectiveScoreConnect,
		IndicatorCatalog:     indicatorCatalogConnect,
		EconomicData:         economicDataConnect,
		AgentToken:           agentConnect,
		Job:                  jobConnect,
		StrategyExperiment:   strategyExperimentConnect,
		StrategyAsset:        strategyAssetConnect,
		MarketRegime:         marketRegimeConnect,
		KlineCache:           klineCacheConnect,
		Onboarding:           onboardingConnect,
		StrategyIde:          strategyIdeConnect,
		IndicatorComposer:    indicatorComposerConnect,
		ResearchDataset:      researchtransport.NewResearchDatasetHandler(dsSvc),
		ResearchUniverse:     researchtransport.NewResearchUniverseHandler(uvSvc),
		ResearchHypothesis:   researchtransport.NewResearchHypothesisHandler(hypSvc),
		ResearchFactor:       researchtransport.NewResearchFactorHandlerWithAI(facReg, facAISvc),
		ResearchSignal:       researchtransport.NewResearchSignalHandler(sigReg),
		ResearchModel:        researchtransport.NewResearchModelHandler(modReg),
		ResearchRobustness:   researchtransport.NewResearchRobustnessHandler(robSvc),
		ResearchReport:       researchtransport.NewResearchReportHandler(),
		ResearchTask:         researchtransport.NewResearchTaskHandler(),
		ResearchLineage:      researchtransport.NewResearchLineageHandler(linSvc),
		ResearchPaperTrading: researchtransport.NewResearchPaperTradingHandler(ptb),
		ResearchFeatureSet:   researchtransport.NewResearchFeatureSetHandler(),
		StrategyAIContext:    researchtransport.NewStrategyAIContextHandler(ctxAsm),
	}, authInterceptor, agentRateLimiter, featureInterceptor, agentAuditInterceptor)

	registerResearchDatasetDelete(mux, dsSvc, authInterceptor)

	return corsMiddleware(parseCORSAllowedOrigins(), mux)
}

func parseCORSAllowedOrigins() []string {
	v := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if v == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(v, ",") {
		s := strings.TrimSpace(p)
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func originAllowed(origin string, allowed []string) bool {
	for _, a := range allowed {
		if origin == a {
			return true
		}
	}
	return false
}

func corsMiddleware(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if len(allowed) == 0 {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else if origin != "" && originAllowed(origin, allowed) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}

		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization,Connect-Protocol-Version,Connect-Timeout-Ms,Grpc-Timeout,Connect-Accept-Encoding")
		w.Header().Set("Access-Control-Expose-Headers", "Connect-Error-Code,Connect-Error-Message")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// researchAccountAdapter adapts the existing account repository to the research AccountRepo interface.
type researchAccountAdapter struct {
	repo *repository.AccountRepository
}

func (a *researchAccountAdapter) GetByID(ctx context.Context, id uuid.UUID) (*researchsvc.AccountRecord, error) {
	acct, err := a.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &researchsvc.AccountRecord{
		ID: acct.ID, UserID: acct.UserID, Broker: acct.BrokerCompany,
		AccountNumber: acct.Login, IsDisabled: acct.IsDisabled,
		IsConnected: !acct.IsDisabled,
	}, nil
}

func (a *researchAccountAdapter) ListByUser(ctx context.Context, userID uuid.UUID) ([]*researchsvc.AccountRecord, error) {
	accts, err := a.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]*researchsvc.AccountRecord, 0, len(accts))
	for _, acct := range accts {
		out = append(out, &researchsvc.AccountRecord{
			ID: acct.ID, UserID: acct.UserID, Broker: acct.BrokerCompany,
			AccountNumber: acct.Login, IsDisabled: acct.IsDisabled,
			IsConnected: !acct.IsDisabled,
		})
	}
	return out, nil
}

func (s *Server) Stop(ctx context.Context) error {
	if s.streamSvc != nil {
		s.streamSvc.StopAllSupervisors()
	}

	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				_ = s.httpServer.Close()
			} else {
				return fmt.Errorf("failed to shutdown HTTP server: %w", err)
			}
		}
	}

	if s.lifecycle != nil {
		s.lifecycle.Stop()
	}

	if s.container != nil && s.container.DB != nil {
		s.container.DB.Close()
	}

	if s.container != nil && s.container.SQLXDB != nil {
		s.container.SQLXDB.Close()
	}

	if s.container != nil && s.container.RedisClient != nil {
		s.container.RedisClient.Close()
	}

	return nil
}

// researchKlineAdapter bridges the container's KlineService to the research package.
// It implements DBKlineRepo, MTKlineFetcher, and SymbolLister.
type researchKlineAdapter struct {
	svc *service.KlineService
}

// ── DBKlineRepo implementation ──

// GetKlines implements researchsvc.DBKlineRepo by querying the local kline_data table.
func (a *researchKlineAdapter) GetKlines(ctx context.Context, symbol, timeframe string, from, to time.Time, limit int) ([]*researchsvc.KlineBar, error) {
	resp, err := a.svc.GetKlinesFromDB(ctx, symbol, timeframe, from, to, limit)
	if err != nil {
		return nil, err
	}
	return klineResponsesToKlineBars(resp, "db"), nil
}

// ── MTKlineFetcher implementation ──

// FetchFromGateway implements researchsvc.MTKlineFetcher by calling the MT gateway.
// MT4/MT5 QuoteHistory/PriceHistoryEx APIs treat the "from" parameter as the END time
// (return bars before this time), so we pass req.To (window end) — not req.From.
// The Normalizer later clips bars before req.From.
func (a *researchKlineAdapter) FetchFromGateway(ctx context.Context, req *researchsvc.KlineFetchRequest) ([]*researchsvc.KlineBar, error) {
	count := researchKlineCount(req)
	svcReq := &service.KlineRequest{
		AccountID: req.AccountID.String(),
		Symbol:    req.Symbol,
		Timeframe: req.Timeframe,
		From:      req.To.Format(time.RFC3339),
		To:        req.To.Format(time.RFC3339),
		Count:     count,
	}
	resp, err := a.svc.GetKlines(ctx, req.UserID, req.AccountID, svcReq)
	if err != nil {
		return nil, fmt.Errorf("kline fetch failed for %s/%s: %w", req.Symbol, req.Timeframe, err)
	}
	return klineResponsesToKlineBars(resp, "mt_gateway"), nil
}

// researchKlineCount estimates the number of bars needed to cover the request window.
// Uses the window duration divided by the bar duration, with a 20% buffer.
func researchKlineCount(req *researchsvc.KlineFetchRequest) int {
	if req.MaxBars > 0 {
		return req.MaxBars
	}
	window := req.To.Sub(req.From)
	if window <= 0 {
		return 2000
	}
	barDur := barDuration(req.Timeframe)
	if barDur <= 0 {
		return 2000
	}
	n := int(window/barDur) + int(float64(window/barDur)*0.2) + 100
	if n < 500 {
		n = 500
	}
	if n > 50000 {
		n = 50000
	}
	return n
}

// barDuration returns the duration of a single bar for the given timeframe.
func barDuration(tf string) time.Duration {
	switch tf {
	case "M1":
		return time.Minute
	case "M5":
		return 5 * time.Minute
	case "M15":
		return 15 * time.Minute
	case "M30":
		return 30 * time.Minute
	case "H1":
		return time.Hour
	case "H4":
		return 4 * time.Hour
	case "D1":
		return 24 * time.Hour
	case "W1":
		return 7 * 24 * time.Hour
	default:
		return time.Hour
	}
}

// ── SymbolLister implementation ──

func (a *researchKlineAdapter) GetDistinctSymbols(ctx context.Context) ([]string, error) {
	return a.svc.GetDistinctSymbolsFromDB(ctx)
}

// klineResponsesToKlineBars converts service.KlineResponse batch to research KlineBar slice.
func klineResponsesToKlineBars(resp []*service.KlineResponse, source string) []*researchsvc.KlineBar {
	out := make([]*researchsvc.KlineBar, 0, len(resp))
	for _, r := range resp {
		if r == nil {
			continue
		}
		ot, _ := time.Parse(time.RFC3339, r.OpenTime)
		ct, _ := time.Parse(time.RFC3339, r.CloseTime)
		out = append(out, &researchsvc.KlineBar{
			Symbol:    r.Symbol,
			Timeframe: r.Timeframe,
			OpenTime:  ot,
			CloseTime: ct,
			Open:      r.OpenPrice,
			High:      r.HighPrice,
			Low:       r.LowPrice,
			Close:     r.ClosePrice,
			Volume:    uint64(r.Volume),
			Source:    source,
		})
	}
	return out
}

// registerResearchDatasetDelete wires a DELETE endpoint for hard-deleting datasets.
func registerResearchDatasetDelete(mux *http.ServeMux, dsSvc researchsvc.DatasetBuilder, auth *interceptor.AuthInterceptor) {
	mux.HandleFunc("DELETE /antrader.ResearchDatasetService/{id}", func(w http.ResponseWriter, r *http.Request) {
		uid, err := auth.UserIDFromHTTP(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		idStr := r.PathValue("id")
		dsID, err := uuid.Parse(idStr)
		if err != nil {
			http.Error(w, "invalid dataset id", http.StatusBadRequest)
			return
		}
		if err := dsSvc.Delete(r.Context(), uid, dsID); err != nil {
			if err.Error() == "unauthorized" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
