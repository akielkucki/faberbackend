package api

import (
	"encoding/json"
	"faberApi/cache"
	"faberApi/db"
	router "faberApi/libraries"
	"faberApi/types"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Register wires all API routes under /api/*
func Register(mux *http.ServeMux, middleware func(http.Handler) http.Handler) error {
	// GET /api/cars
	if err := router.ServeRoute("/api/cars", mux, getCarsHandler, middleware); err != nil {
		return err
	}
	// POST, DELETE /api/images
	if err := router.ServeRoute("/api/images", mux, imagesHandler, middleware); err != nil {
		return err
	}
	// POST, PATCH, DELETE /api/car/:id -> register prefix and parse id inside handler
	if err := router.ServeRoute("/api/car/", mux, carByIDHandler, middleware); err != nil {
		return err
	}

	if err := router.ServeRoute("/api/cars/new", mux, createCarHandler, middleware); err != nil {
		return err
	}
	return nil
}

// Handlers
func getCarsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cache.FindAllCarsWithMemCache())
}
func createCarHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPost {
		var req carRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		car := req.Car

		if err := db.DB.Create(&car).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// images by urls if provided
		for idx, url := range req.ImageURLs {
			if strings.TrimSpace(url) == "" {
				continue
			}
			img := types.CarImage{CarID: car.ID, URL: url, Order: idx}
			if e := db.DB.Create(&img).Error; e != nil {
				log.Printf("failed to insert image for car %d: %v", car.ID, e)
			}
		}
		// invalidate cache of cars list
		cache.InvalidateCache("all_cars")
		json.NewEncoder(w).Encode(map[string]uint{"id": car.ID})
	}
}

type imageCreateReq struct {
	CarID uint   `json:"carId"`
	URL   string `json:"url"`
	Order int    `json:"order"`
}

type imageDeleteReq struct {
	ID  *uint  `json:"id"`
	URL string `json:"url"`
}

func imagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodPost:
		var req imageCreateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.CarID == 0 || strings.TrimSpace(req.URL) == "" {
			http.Error(w, "carId and url are required", http.StatusBadRequest)
			return
		}
		img := types.CarImage{CarID: req.CarID, URL: req.URL, Order: req.Order}
		if err := db.DB.Create(&img).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"id": img.ID, "url": img.URL, "carId": img.CarID})
	case http.MethodDelete:
		var req imageDeleteReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var err error
		if req.ID != nil {
			err = db.DB.Delete(&types.CarImage{}, *req.ID).Error
		} else if strings.TrimSpace(req.URL) != "" {
			err = db.DB.Where("url = ?", req.URL).Delete(&types.CarImage{}).Error
		} else {
			http.Error(w, "id or url required", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type carRequest struct {
	types.Car
	ImageURLs []string `json:"imageUrls"`
}

func carByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// Expect path like /api/car/{id}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 { // [api,car,{id}]
		http.Error(w, "car id required", http.StatusBadRequest)
		return
	}
	idStr := parts[2]
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		http.Error(w, "invalid car id", http.StatusBadRequest)
		return
	}
	id := uint(id64)

	switch r.Method {

	case http.MethodPatch:
		var req carRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// ensure car exists
		var existing types.Car
		if err := db.DB.First(&existing, id).Error; err != nil {
			http.Error(w, "car not found", http.StatusNotFound)
			return
		}

		// update fields from req.Car (ignoring zero-default only when provided via PATCH) – use map decode
		updates := map[string]interface{}{}
		// marshal then unmarshal into map to respect provided fields
		dec := json.NewDecoder(strings.NewReader(""))
		_ = dec // silence
		// Manually copy selected fields to avoid overwriting unintentionally
		if req.Brand != "" {
			updates["brand"] = req.Brand
		}
		if req.Name != "" {
			updates["name"] = req.Name
		}
		if req.Price != 0 {
			updates["price"] = req.Price
		}
		if req.Note != "" {
			updates["note"] = req.Note
		}
		if req.CarType != "" {
			updates["car_type"] = req.CarType
		}
		if req.FuelType != "" {
			updates["fuel_type"] = req.FuelType
		}
		if req.Condition != 0 {
			updates["condition"] = req.Condition
		}
		if req.Color != "" {
			updates["color"] = req.Color
		}
		if req.Cylinder != 0 {
			updates["cylinder"] = req.Cylinder
		}
		if req.CC != 0 {
			updates["cc"] = req.CC
		}
		if req.Year != 0 {
			updates["year"] = req.Year
		}
		if req.KM != 0 {
			updates["km"] = req.KM
		}
		if req.LandingImage != "" {
			updates["landing_image"] = req.LandingImage
		}
		if req.IsLanding {
			updates["is_landing"] = req.IsLanding
		}

		if len(updates) > 0 {
			if err := db.DB.Model(&types.Car{}).Where("id = ?", id).Updates(updates).Error; err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		if req.ImageURLs != nil { // replace set
			if err := db.DB.Where("car_id = ?", id).Delete(&types.CarImage{}).Error; err == nil {
				for idx, url := range req.ImageURLs {
					if strings.TrimSpace(url) == "" {
						continue
					}
					_ = db.DB.Create(&types.CarImage{CarID: id, URL: url, Order: idx}).Error
				}
			}
		}
		cache.InvalidateCache("all_cars")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	case http.MethodDelete:
		if err := db.DB.Delete(&types.Car{}, id).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cache.InvalidateCache("all_cars")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
