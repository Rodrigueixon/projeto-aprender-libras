package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/auth"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/config"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/content"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/courses"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/dictionary"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/exercises"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/handlers"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/response"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/lessons"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/progress"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/reviews"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/users"
	"github.com/go-chi/chi/v5"
)

// Dependencies agrupa as dependências injetadas no roteador HTTP.
type Dependencies struct {
	Config           config.Config
	Logger           *slog.Logger
	DB               *database.DB
	ReadinessChecker handlers.ReadinessChecker
	AuthVerifier     auth.Verifier
	RateLimiter      *middleware.RateLimiter
}

// NewRouter monta o roteador Chi com middlewares padrão e rotas versionadas /api/v1.
func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(deps.Logger))
	r.Use(middleware.Recoverer(deps.Logger))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(deps.Config.CORSAllowedOrigins))
	if deps.RateLimiter != nil {
		r.Use(deps.RateLimiter.Handler)
	}

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		response.Problem(
			w,
			middleware.GetRequestID(req.Context()),
			http.StatusNotFound,
			"https://sinaliza.edu/errors/not-found",
			"Recurso não encontrado",
			"A rota solicitada não existe.",
		)
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		response.Problem(
			w,
			middleware.GetRequestID(req.Context()),
			http.StatusMethodNotAllowed,
			"https://sinaliza.edu/errors/method-not-allowed",
			"Método não permitido",
			"O método HTTP utilizado não é suportado para esta rota.",
		)
	})

	checker := deps.ReadinessChecker
	if checker == nil && deps.DB != nil {
		checker = deps.DB
	}

	systemHandler := handlers.NewSystemHandler(checker, handlers.BuildInfo{
		Service:     "sinaliza-api",
		APIVersion:  "v1",
		Version:     deps.Config.AppVersion,
		Commit:      deps.Config.GitCommit,
		Environment: deps.Config.AppEnv,
	})

	r.Get("/healthz", systemHandler.Healthz)
	r.Get("/readyz", systemHandler.Readyz)

	r.Route("/api/v1", func(v1 chi.Router) {
		v1.Get("/version", systemHandler.Version)

		// Monta rotas de negócio somente quando o pool de banco estiver disponível.
		if deps.DB == nil {
			return
		}

		usersSvc := users.NewService(deps.DB)
		usersHandler := users.NewHandler(usersSvc)
		coursesHandler := courses.NewHandler(courses.NewService(deps.DB))
		lessonsHandler := lessons.NewHandler(lessons.NewService(deps.DB))
		exercisesHandler := exercises.NewHandler(exercises.NewService(deps.DB))
		dictionaryHandler := dictionary.NewHandler(dictionary.NewService(deps.DB))
		progressHandler := progress.NewHandler(progress.NewService(deps.DB))
		reviewsHandler := reviews.NewHandler(reviews.NewService(deps.DB))
		contentHandler := content.NewHandler(content.NewService(deps.DB))

		verifier := deps.AuthVerifier
		if verifier == nil {
			verifier = auth.NewJWTVerifier(
				deps.Config.SupabaseJWKSURL,
				deps.Config.SupabaseJWTSecret,
				deps.Config.SupabaseIssuer,
				deps.Config.SupabaseAudience,
			)
		}
		authMW := auth.NewMiddleware(verifier, usersSvc)

		// Autenticação nativa própria (Argon2id + JWT HS256 + refresh token HttpOnly rotacionado)
		nativeAuthSvc := auth.NewNativeService(
			deps.DB,
			deps.Config.SupabaseJWTSecret,
			deps.Config.SupabaseIssuer,
			deps.Config.SupabaseAudience,
		)
		nativeAuthHandler := auth.NewNativeHandler(nativeAuthSvc, deps.Config.AppEnv == "production")
		authRateLimiter := middleware.NewRateLimiter(nil, 15, time.Minute)

		v1.Route("/auth", func(authR chi.Router) {
			authR.With(authRateLimiter.Handler).Post("/register", nativeAuthHandler.Register)
			authR.With(authRateLimiter.Handler).Post("/login", nativeAuthHandler.Login)
			authR.Post("/refresh", nativeAuthHandler.Refresh)
			authR.Post("/logout", nativeAuthHandler.Logout)
		})

		// Catálogo público de cursos (enriquecido com progresso/matrícula quando autenticado)
		v1.Group(func(pub chi.Router) {
			pub.Use(authMW.OptionalAuthenticate)
			pub.Get("/courses", coursesHandler.ListCourses)
			pub.Get("/courses/{courseId}", coursesHandler.GetCourse)
			pub.Get("/courses/{courseId}/units", coursesHandler.ListUnits)
		})

		// Rotas autenticadas (Estudante, Instrutor e Admin)
		v1.Group(func(priv chi.Router) {
			priv.Use(authMW.Authenticate)

			// Perfil e Preferências de Acessibilidade
			priv.Get("/me", usersHandler.GetMe)
			priv.Patch("/me/profile", usersHandler.UpdateProfile)
			priv.Patch("/me/preferences", usersHandler.UpdatePreferences)

			// Matrícula
			priv.Post("/courses/{courseId}/enroll", coursesHandler.Enroll)

			// Lições e Exercícios
			priv.Get("/lessons/{lessonId}", lessonsHandler.GetLesson)
			priv.Get("/lessons/{lessonId}/exercises", exercisesHandler.ListLessonExercises)
			priv.Post("/lessons/{lessonId}/exercises/{exerciseId}/attempts", exercisesHandler.SubmitAttempt)
			priv.Post("/lessons/{lessonId}/complete", progressHandler.CompleteLesson)

			// Dicionário Visual
			priv.Get("/dictionary", dictionaryHandler.Search)
			priv.Get("/dictionary/{entryId}", dictionaryHandler.GetDetail)

			// Progresso e Domínio
			priv.Get("/progress", progressHandler.GetSummary)
			priv.Get("/progress/history", progressHandler.GetHistory)

			// Revisão Espaçada (SRS)
			priv.Get("/reviews/due", reviewsHandler.ListDue)
			priv.Post("/reviews/{entryId}/submit", reviewsHandler.SubmitReview)

			// Gestão de Conteúdo (Instrutor e Admin)
			priv.Route("/content", func(ct chi.Router) {
				ct.Use(auth.RequireRoles(auth.RoleInstructor, auth.RoleAdmin))
				ct.Get("/courses", contentHandler.ListCourses)
				ct.Post("/courses", contentHandler.CreateCourse)
				ct.Put("/courses/{courseId}", contentHandler.UpdateCourse)
				ct.Post("/courses/{courseId}/units", contentHandler.CreateUnit)
				ct.Put("/units/{unitId}", contentHandler.UpdateUnit)
				ct.Post("/units/{unitId}/lessons", contentHandler.CreateLesson)
				ct.Put("/lessons/{lessonId}", contentHandler.UpdateLesson)
				ct.Post("/dictionary", contentHandler.CreateDictionaryEntry)
				ct.Post("/media", contentHandler.RegisterMedia)
				ct.Post("/lessons/{lessonId}/exercises", contentHandler.CreateExercise)
				ct.Post("/{entityType}/{entityId}/submit-review", contentHandler.SubmitReview)
				ct.Post("/{entityType}/{entityId}/publish", contentHandler.PublishContent)
				ct.Post("/{entityType}/{entityId}/archive", contentHandler.ArchiveContent)
				ct.Get("/history", contentHandler.ListHistory)

				// Operações restritas exclusivamente ao Admin
				ct.Group(func(adm chi.Router) {
					adm.Use(auth.RequireRoles(auth.RoleAdmin))
					adm.Post("/courses/{courseId}/instructors", contentHandler.AssignInstructor)
					adm.Post("/{entityType}/{entityId}/validate", contentHandler.ValidateContent)
				})
			})

			// Administração de Usuários e Permissões (Admin)
			priv.Route("/admin", func(adm chi.Router) {
				adm.Use(auth.RequireRoles(auth.RoleAdmin))
				adm.Get("/users", usersHandler.ListAdminUsers)
				adm.Patch("/users/{userId}/role", usersHandler.UpdateAdminUserRole)
			})
		})
	})

	return r
}
