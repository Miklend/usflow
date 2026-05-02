package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"usflow/services/api/internal/auth"
	"usflow/services/api/internal/config"
	"usflow/services/api/internal/transport/http/handlers"
	hmw "usflow/services/api/internal/transport/http/middleware"
	"usflow/services/api/internal/usecase"
)

type Deps struct {
	Config  config.Config
	Usecase *usecase.Usecases
	JWT     *auth.JWT
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * 1e9))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{d.Config.AllowedOrigins},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	h := handlers.New(handlers.Deps{Usecase: d.Usecase})

	r.Get("/health", h.Health)
	r.Route("/auth", func(r chi.Router) {
		r.Post("/telegram", h.AuthTelegram)
		r.Post("/telegram-webapp", h.AuthTelegramWebApp)
	})

	r.Group(func(r chi.Router) {
		r.Use(hmw.JWTAuth(d.JWT))

		r.Route("/rooms", func(r chi.Router) {
			r.Post("/", h.CreateRoom)
			r.Get("/", h.ListRooms)
			r.Get("/{room_id}", h.GetRoom)
			r.Get("/{room_id}/members", h.ListRoomMembers)
			r.Post("/{room_id}/invite", h.InviteToRoom)
			r.Post("/join", h.JoinRoom)

			r.Post("/{room_id}/test-members", h.CreateTestMember)
			r.Get("/{room_id}/test-members", h.ListTestMembers)
			r.Get("/{room_id}/activities", h.ListRoomActivities)
			r.Get("/{room_id}/matches", h.ListRoomMatches)
			r.Post("/{room_id}/activities/{activity_id}/swipes", h.CreateOrUpdateSwipe)
		})

		r.Delete("/test-members/{test_member_id}", h.DeleteTestMember)

		r.Route("/activity-groups", func(r chi.Router) {
			r.Post("/", h.CreateActivityGroup)
			r.Get("/", h.ListActivityGroups)
			r.Get("/{activity_group_id}", h.GetActivityGroup)
			r.Patch("/{activity_group_id}", h.UpdateActivityGroup)
			r.Delete("/{activity_group_id}", h.DeleteActivityGroup)
		})

		r.Route("/activities", func(r chi.Router) {
			r.Post("/", h.CreateActivity)
			r.Get("/", h.ListActivities)
			r.Get("/{activity_id}", h.GetActivity)
			r.Patch("/{activity_id}", h.UpdateActivity)
			r.Delete("/{activity_id}", h.DeleteActivity)
			r.Patch("/{activity_id}/visibility", h.ReplaceActivityVisibility)
		})

		r.Get("/matches/{match_id}", h.GetMatch)
	})

	return r
}

