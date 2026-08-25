package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func buildRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(recoverMiddleware)
	r.Use(jsonMiddleware)
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/api/status", deps.handleStatus)
	r.Route("/api/entities", func(r chi.Router) {
		r.Get("/", deps.handleEntitiesList)
		r.Post("/", deps.handleEntityRegister)
		r.Get("/{id}", deps.handleEntityGet)
		r.Put("/{id}", deps.handleEntityUpdate)
		r.Delete("/{id}", deps.handleEntityRemove)
	})
	r.Route("/api/zones", func(r chi.Router) {
		r.Get("/", deps.handleZonesList)
		r.Post("/", deps.handleZoneAdd)
		r.Get("/{id}/entities", deps.handleZoneEntities)
	})
	r.Route("/api/hoists", func(r chi.Router) {
		r.Get("/", deps.handleHoistsList)
		r.Get("/{id}", deps.handleHoistGet)
		r.Post("/{id}/move", deps.handleHoistMove)
		r.Post("/{id}/overload", deps.handleHoistOverload)
		r.Post("/restore", deps.handleHoistsRestore)
	})
	r.Route("/api/lifts", func(r chi.Router) {
		r.Get("/", deps.handleLiftsList)
		r.Get("/{id}", deps.handleLiftGet)
		r.Post("/{id}/move", deps.handleLiftMove)
		r.Post("/{id}/maintenance-lockout", deps.handleLiftLockout)
		r.Post("/restore", deps.handleLiftsRestore)
	})
	r.Route("/api/lights", func(r chi.Router) {
		r.Get("/", deps.handleLightsList)
		r.Get("/{id}", deps.handleLightGet)
		r.Get("/{id}/output", deps.handleLightOutput)
		r.Get("/presets", deps.handlePresetsList)
		r.Post("/presets", deps.handlePresetSave)
		r.Post("/{id}/preset", deps.handleLightSelectPreset)
		r.Post("/{id}/preset-update", deps.handleLightUpdatePreset)
		r.Post("/{id}/follow-spot", deps.handleLightFollowSpot)
		r.Post("/{id}/fade", deps.handleLightFade)
		r.Post("/{id}/circuit", deps.handleLightCircuit)
	})
	r.Route("/api/cues", func(r chi.Router) {
		r.Get("/", deps.handleCuesList)
		r.Get("/last", deps.handleCueLast)
		r.Get("/{id}", deps.handleCueGet)
		r.Post("/", deps.handleCueCreate)
		r.Post("/{id}/run", deps.handleCueRun)
		r.Post("/{id}/restore", deps.handleCuesRestore)
		r.Post("/dispatch", deps.handleCueDispatch)
		r.Post("/gradient", deps.handleCueGradient)
		r.Post("/reset", deps.handleCueReset)
	})
	r.Route("/api/safety", func(r chi.Router) {
		r.Get("/status", deps.handleSafetyStatus)
		r.Post("/e-stop", deps.handleEStopSet)
		r.Post("/e-stop/release", deps.handleEStopRelease)
		r.Post("/stage/confirm-clear", deps.handleStageClear)
		r.Post("/zones/{zoneID}/confirm", deps.handleZoneConfirm)
		r.Post("/interlock-release", deps.handleInterlockRelease)
		r.Post("/maintenance-release", deps.handleMaintenanceRelease)
		r.Post("/overload-reset", deps.handleOverloadReset)
	})
	r.Route("/api/tracks", func(r chi.Router) {
		r.Get("/", deps.handleTracksList)
		r.Post("/", deps.handleTrackAdd)
		r.Get("/{id}/mapping", deps.handleTrackMapping)
		r.Post("/{id}/mapping", deps.handleTrackInstallMapping)
		r.Post("/{id}/extend", deps.handleTrackExtend)
	})
	r.Route("/api/wagons", func(r chi.Router) {
		r.Get("/", deps.handleWagonsList)
		r.Post("/{id}/move", deps.handleWagonMove)
	})
	r.Route("/api/quota", func(r chi.Router) {
		r.Get("/", deps.handleQuotaList)
		r.Get("/{id}", deps.handleQuotaGet)
		r.Get("/{id}/ledger-total", deps.handleQuotaLedgerTotal)
		r.Post("/{id}/consume", deps.handleQuotaConsume)
		r.Post("/{id}/release", deps.handleQuotaRelease)
		r.Post("/{id}/reset", deps.handleQuotaReset)
	})
	r.Route("/api/scenery", func(r chi.Router) {
		r.Get("/", deps.handleSceneryList)
		r.Get("/nearest", deps.handleSceneryNearest)
		r.Post("/", deps.handleSceneryAdd)
	})
	r.Get("/api/audit", deps.handleAuditList)
	return r
}
