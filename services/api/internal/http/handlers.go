package http

import (
	"context"
	"io"
	stdhttp "net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"vikings/services/api/internal/auth"
	"vikings/services/api/internal/middleware"
	"vikings/services/api/internal/model"
	"vikings/services/api/internal/service"
	"vikings/services/api/internal/store"
)

type API struct {
	store      *store.Store
	auth       *auth.Service
	feed       *service.FeedService
	quote      *service.QuoteService
	moderation *service.ModerationService
	uploadDir  string
}

func NewAPI(store *store.Store, auth *auth.Service, feed *service.FeedService, quote *service.QuoteService, moderation *service.ModerationService, uploadDir string) *API {
	return &API{store: store, auth: auth, feed: feed, quote: quote, moderation: moderation, uploadDir: uploadDir}
}

func (api *API) Health(c *gin.Context) {
	checks := map[string]model.HealthCheck{
		"mysql": {OK: true, Message: "connected"},
		"redis": {OK: true, Message: "connected"},
	}
	statusCode := 200
	status := "ok"

	if err := api.store.CheckMySQL(c.Request.Context()); err != nil {
		statusCode = 503
		status = "degraded"
		checks["mysql"] = model.HealthCheck{OK: false, Message: err.Error()}
	}
	if err := api.store.CheckRedis(c.Request.Context()); err != nil {
		statusCode = 503
		status = "degraded"
		checks["redis"] = model.HealthCheck{OK: false, Message: err.Error()}
	}

	c.JSON(statusCode, model.HealthResponse{Status: status, Service: "vikings-api", Checks: checks})
}

func (api *API) Register(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	result, err := api.auth.Register(c.Request.Context(), req.Email, req.Password, req.Nickname)
	if err != nil {
		api.writeAuthError(c, err)
		return
	}
	c.JSON(201, result)
}

func (api *API) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	result, err := api.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		api.writeAuthError(c, err)
		return
	}
	c.JSON(200, result)
}

func (api *API) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken"`
	}
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.RefreshToken) == "" {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	result, err := api.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, result)
}

func (api *API) Me(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	user, err := api.auth.Me(c.Request.Context(), userID)
	if err != nil {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(200, gin.H{"user": user})
}

func (api *API) PublicFeed(c *gin.Context) {
	mode := strings.TrimSpace(c.Query("mode"))
	if mode != "" && mode != model.PreferenceMulti {
		c.JSON(400, gin.H{"error": "mode must be multi"})
		return
	}
	limit := parseLimit(c.Query("limit"))
	result, err := api.feed.GetPublicFeed(c.Request.Context(), api.optionalViewerID(c), c.Query("cursor"), limit)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, result)
}

func (api *API) PrivateFeed(c *gin.Context) {
	mode := strings.TrimSpace(c.Query("mode"))
	if mode != "" && mode != model.PreferenceSingle {
		c.JSON(400, gin.H{"error": "mode must be single"})
		return
	}
	userID, _ := middleware.UserIDFromContext(c)
	limit := parseLimit(c.Query("limit"))
	result, err := api.feed.GetPrivateFeed(c.Request.Context(), userID, c.Query("cursor"), limit)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, result)
}

func (api *API) UpdatePreferenceMode(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	var req struct {
		PreferenceMode string `json:"preferenceMode"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	if req.PreferenceMode != model.PreferenceSingle && req.PreferenceMode != model.PreferenceMulti {
		c.JSON(400, gin.H{"error": "preferenceMode must be single or multi"})
		return
	}
	if err := api.store.UpdatePreferenceMode(c.Request.Context(), userID, req.PreferenceMode); err != nil {
		c.JSON(500, gin.H{"error": "update preference failed"})
		return
	}
	c.JSON(200, gin.H{"preferenceMode": req.PreferenceMode})
}

func (api *API) CreateQuote(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	var req struct {
		Content    string `json:"content"`
		Visibility string `json:"visibility"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	result, err := api.quote.CreateQuote(c.Request.Context(), userID, req.Content, req.Visibility)
	if err != nil {
		api.writeQuoteError(c, err, "create quote failed")
		return
	}
	c.JSON(201, result)
}

func (api *API) LikeQuote(c *gin.Context) {
	api.mutateQuote(c, api.quote.LikeQuote)
}

func (api *API) FavoriteQuote(c *gin.Context) {
	api.mutateQuote(c, api.quote.FavoriteQuote)
}

func (api *API) mutateQuote(c *gin.Context, fn func(context.Context, int64, string, int64) (*service.InteractionResult, error)) {
	userID, _ := middleware.UserIDFromContext(c)
	quoteID, err := strconv.ParseInt(c.Param("quoteId"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid quoteId"})
		return
	}
	var req struct {
		Source string `json:"source"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	result, err := fn(c.Request.Context(), userID, strings.TrimSpace(req.Source), quoteID)
	if err != nil {
		api.writeQuoteError(c, err, "operation failed")
		return
	}
	c.JSON(200, result)
}

func (api *API) CreateComment(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	quoteID, err := strconv.ParseInt(c.Param("quoteId"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid quoteId"})
		return
	}
	var req struct {
		Source           string `json:"source"`
		Text             string `json:"text"`
		VoiceURL         string `json:"voiceUrl"`
		VoiceDurationSec *int   `json:"voiceDurationSec"`
		VoiceSizeBytes   *int64 `json:"voiceSizeBytes"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	var textPtr *string
	if strings.TrimSpace(req.Text) != "" {
		text := strings.TrimSpace(req.Text)
		textPtr = &text
	}
	var voiceURL *string
	if strings.TrimSpace(req.VoiceURL) != "" {
		trimmed := strings.TrimSpace(req.VoiceURL)
		voiceURL = &trimmed
	}
	result, commentCount, err := api.quote.CreateComment(c.Request.Context(), service.CreateCommentInput{
		UserID:           userID,
		QuoteSource:      strings.TrimSpace(req.Source),
		QuoteID:          quoteID,
		Text:             textPtr,
		VoiceURL:         voiceURL,
		VoiceDurationSec: req.VoiceDurationSec,
		VoiceSizeBytes:   req.VoiceSizeBytes,
	})
	if err != nil {
		api.writeQuoteError(c, err, "create comment failed")
		return
	}
	c.JSON(201, gin.H{"comment": result, "commentCount": commentCount})
}

func (api *API) ListComments(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	quoteID, err := strconv.ParseInt(c.Param("quoteId"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid quoteId"})
		return
	}
	comments, err := api.quote.ListComments(
		c.Request.Context(),
		userID,
		strings.TrimSpace(c.Query("source")),
		quoteID,
		c.Query("cursor"),
		parseLimit(c.Query("limit")),
	)
	if err != nil {
		api.writeQuoteError(c, err, "list comments failed")
		return
	}
	c.JSON(200, comments)
}

func (api *API) LikeComment(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	commentID, err := strconv.ParseInt(c.Param("commentId"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid commentId"})
		return
	}
	result, err := api.quote.ToggleCommentLike(c.Request.Context(), userID, commentID)
	if err != nil {
		api.writeQuoteError(c, err, "like comment failed")
		return
	}
	c.JSON(200, result)
}

func (api *API) IssueVoiceUploadURL(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	var req struct {
		DurationSec int   `json:"durationSec"`
		SizeBytes   int64 `json:"sizeBytes"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	result, err := api.quote.IssueVoiceUploadURL(c.Request.Context(), userID, req.DurationSec, req.SizeBytes)
	if err != nil {
		api.writeQuoteError(c, err, "issue upload url failed")
		return
	}
	c.JSON(200, result)
}

func (api *API) UploadVoice(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	objectKey := strings.TrimPrefix(c.Param("objectKey"), "/")
	if !strings.HasPrefix(objectKey, "voice/"+strconv.FormatInt(userID, 10)+"/") {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}
	target := filepath.Join(api.uploadDir, filepath.FromSlash(objectKey))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		c.JSON(500, gin.H{"error": "create upload dir failed"})
		return
	}
	file, err := os.Create(target)
	if err != nil {
		c.JSON(500, gin.H{"error": "open upload file failed"})
		return
	}
	defer file.Close()
	reader := stdhttp.MaxBytesReader(c.Writer, c.Request.Body, service.MaxVoiceSizeBytes)
	if _, err := io.Copy(file, reader); err != nil {
		c.JSON(400, gin.H{"error": "upload failed"})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (api *API) CreateReport(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	var req struct {
		TargetType   string `json:"targetType"`
		TargetSource string `json:"targetSource"`
		TargetID     int64  `json:"targetId"`
		Reason       string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	err := api.moderation.CreateReport(c.Request.Context(), service.CreateReportInput{
		ReporterID:   userID,
		TargetType:   req.TargetType,
		TargetSource: req.TargetSource,
		TargetID:     req.TargetID,
		Reason:       req.Reason,
	})
	if err != nil {
		switch err {
		case service.ErrInvalidReport:
			c.JSON(400, gin.H{"error": err.Error()})
		case service.ErrRateLimited:
			c.JSON(429, gin.H{"error": err.Error()})
		case service.ErrDuplicateReport:
			c.JSON(409, gin.H{"error": err.Error()})
		default:
			c.JSON(500, gin.H{"error": "create report failed"})
		}
		return
	}
	c.JSON(201, gin.H{"ok": true})
}

func (api *API) ImportSystemQuotes(c *gin.Context) {
	var req struct {
		Quotes []service.ImportSystemQuoteInput `json:"quotes"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	if err := api.moderation.ImportSystemQuotes(c.Request.Context(), req.Quotes); err != nil {
		c.JSON(500, gin.H{"error": "import system quotes failed"})
		return
	}
	c.JSON(200, gin.H{"ok": true, "count": len(req.Quotes)})
}

func (api *API) AddKeywords(c *gin.Context) {
	var req struct {
		Keywords []string `json:"keywords"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	if err := api.moderation.AddKeywords(c.Request.Context(), req.Keywords); err != nil {
		c.JSON(500, gin.H{"error": "add keywords failed"})
		return
	}
	c.JSON(200, gin.H{"ok": true, "count": len(req.Keywords)})
}

func (api *API) writeAuthError(c *gin.Context, err error) {
	switch err {
	case auth.ErrEmailExists:
		c.JSON(409, gin.H{"error": err.Error()})
	case auth.ErrInvalidEmail, auth.ErrInvalidPassword, auth.ErrInvalidNickname:
		c.JSON(400, gin.H{"error": err.Error()})
	case auth.ErrInvalidCredential, auth.ErrUnauthorized:
		c.JSON(401, gin.H{"error": err.Error()})
	default:
		c.JSON(500, gin.H{"error": "auth failed"})
	}
}

func (api *API) writeQuoteError(c *gin.Context, err error, fallback string) {
	switch err {
	case service.ErrInvalidVisibility, service.ErrInvalidContent, service.ErrInvalidComment, service.ErrInvalidQuoteSource, service.ErrVoiceTooLong, service.ErrVoiceTooLarge, service.ErrSensitiveContent:
		c.JSON(400, gin.H{"error": err.Error()})
	case service.ErrQuoteNotFound:
		c.JSON(404, gin.H{"error": err.Error()})
	case service.ErrQuoteForbidden:
		c.JSON(403, gin.H{"error": err.Error()})
	default:
		c.JSON(500, gin.H{"error": fallback})
	}
}

func parseLimit(raw string) int {
	if raw == "" {
		return 10
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 10
	}
	return value
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Writer.Header().Set("Vary", "Origin")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, OPTIONS")
		if c.Request.Method == stdhttp.MethodOptions {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func NewRouter(api *API, authMiddleware *middleware.AuthMiddleware, uploadDir string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), corsMiddleware())
	router.Static("/uploads", uploadDir)
	router.GET("/api/health", api.Health)

	v1 := router.Group("/api/v1")
	{
		v1.POST("/auth/register", api.Register)
		v1.POST("/auth/login", api.Login)
		v1.POST("/auth/refresh", api.Refresh)
		v1.GET("/feed/public", api.PublicFeed)
	}

	authorized := v1.Group("/")
	authorized.Use(authMiddleware.RequireAuth())
	{
		authorized.GET("/auth/me", api.Me)
		authorized.GET("/users/me", api.Me)
		authorized.GET("/feed/private", api.PrivateFeed)
		authorized.PATCH("/users/me/preference-mode", api.UpdatePreferenceMode)
		authorized.POST("/quotes", api.CreateQuote)
		authorized.POST("/quotes/:quoteId/like", api.LikeQuote)
		authorized.POST("/quotes/:quoteId/favorite", api.FavoriteQuote)
		authorized.POST("/quotes/:quoteId/comments", api.CreateComment)
		authorized.GET("/quotes/:quoteId/comments", api.ListComments)
		authorized.POST("/comments/:commentId/like", api.LikeComment)
		authorized.POST("/comments/voice/upload-url", api.IssueVoiceUploadURL)
		authorized.PUT("/uploads/*objectKey", api.UploadVoice)
		authorized.POST("/reports", api.CreateReport)
	}

	admin := authorized.Group("/admin")
	admin.Use(authMiddleware.RequireAdmin())
	{
		admin.POST("/system-quotes/import", api.ImportSystemQuotes)
		admin.POST("/moderation/keywords", api.AddKeywords)
	}

	return router
}

func (api *API) optionalViewerID(c *gin.Context) int64 {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == "" {
		return 0
	}
	userID, err := api.store.FindUserIDByAccessToken(c.Request.Context(), token)
	if err != nil {
		return 0
	}
	return userID
}
