package location

import (
	"net/http"
	"time"

	"geofence/internal/httpx"
	"geofence/internal/ratelimit"
)

type Handler struct {
	svc     *Service
	limiter *ratelimit.Limiter
}

func NewHandler(svc *Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, limiter: limiter}
}

type updateGeofence struct {
	GeofenceID   string `json:"geofence_id"`
	GeofenceName string `json:"geofence_name"`
	Status       string `json:"status"`
}

type updateResponse struct {
	httpx.Meta
	VehicleID        string           `json:"vehicle_id"`
	LocationUpdated  bool             `json:"location_updated"`
	CurrentGeofences []updateGeofence `json:"current_geofences"`
}

// Update handles POST /vehicles/location.
func (h *Handler) Update(r *http.Request) (int, httpx.Timed, error) {
	var req UpdateRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return 0, nil, err
	}
	u, err := req.Parse()
	if err != nil {
		return 0, nil, httpx.BadRequest(err.Error())
	}
	if ok, retryAfter := h.limiter.Allow(u.VehicleID); !ok {
		return 0, nil, httpx.TooManyRequests(retryAfter)
	}
	zones, err := h.svc.Apply(r.Context(), u)
	if err != nil {
		return 0, nil, err
	}
	resp := &updateResponse{
		VehicleID:        u.VehicleID,
		LocationUpdated:  true,
		CurrentGeofences: make([]updateGeofence, 0, len(zones)),
	}
	for _, z := range zones {
		resp.CurrentGeofences = append(resp.CurrentGeofences,
			updateGeofence{GeofenceID: z.ID, GeofenceName: z.Name, Status: "inside"})
	}
	return http.StatusOK, resp, nil
}

type currentLocation struct {
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}

type currentGeofence struct {
	GeofenceID   string `json:"geofence_id"`
	GeofenceName string `json:"geofence_name"`
	Category     string `json:"category"`
}

type currentResponse struct {
	httpx.Meta
	VehicleID        string            `json:"vehicle_id"`
	VehicleNumber    string            `json:"vehicle_number"`
	CurrentLocation  *currentLocation  `json:"current_location"` // null until the first update
	CurrentGeofences []currentGeofence `json:"current_geofences"`
}

// Get handles GET /vehicles/location/{vehicle_id}.
func (h *Handler) Get(r *http.Request) (int, httpx.Timed, error) {
	vehicleID := r.PathValue("vehicle_id")
	st, err := h.svc.Current(r.Context(), vehicleID)
	if err != nil {
		return 0, nil, err
	}
	resp := &currentResponse{
		VehicleID:        vehicleID,
		VehicleNumber:    st.VehicleNumber,
		CurrentGeofences: make([]currentGeofence, 0, len(st.Zones)),
	}
	if st.Latest != nil {
		resp.CurrentLocation = &currentLocation{
			Latitude: st.Latest.Latitude, Longitude: st.Latest.Longitude, Timestamp: st.Latest.Timestamp,
		}
	}
	for _, z := range st.Zones {
		resp.CurrentGeofences = append(resp.CurrentGeofences,
			currentGeofence{GeofenceID: z.ID, GeofenceName: z.Name, Category: z.Category})
	}
	return http.StatusOK, resp, nil
}
