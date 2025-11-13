package main

import (
	"encoding/json"
	"faberApi/cache"
	"faberApi/db"
	router "faberApi/libraries"
	. "faberApi/middleware"
	apiRoutes "faberApi/routes/api"
	"faberApi/types"
	"log"
	"net/http"
	"runtime"
	"strconv"
	"time"
)

type Server struct {
	Port int
	Host string
}

func writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
	}
}

func main() {
	db.InitDB()
	db.CreateTables()
	mux := http.NewServeMux()
	publicMiddleware := Use(
		CorsMiddleware,
		Logging,
	)
	server := &Server{Port: 8080, Host: "localhost"}
	//privateMiddleware := Use(
	//	Logging,
	//	CorsMiddleware,
	//	AuthMiddleware,
	//)

	// Register API routes
	err := apiRoutes.Register(mux, publicMiddleware)
	if err != nil {
		log.Fatal(err)
	}
	err = router.ServeRoute("/", mux, HomeController, publicMiddleware)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Server started on " + "http://" + server.Host + ":" + strconv.Itoa(server.Port))
	http.ListenAndServe(":8080", mux)
}
func HomeController(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	healthStats := getHealthStats()

	response := map[string]interface{}{
		"status":    "healthy",
		"message":   "Faber API is running",
		"timestamp": time.Now().Format(time.RFC3339),
		"health":    healthStats,
	}

	json.NewEncoder(w).Encode(response)
}

func getHealthStats() map[string]interface{} {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Database health check
	dbHealth := make(chan map[string]interface{}, 1)
	go func() {
		dbHealth <- checkDatabaseHealth()
	}()

	dbResult := <-dbHealth
	// Cache stats
	cacheStats := getCacheStats()

	uptime := time.Since(startTime)

	return map[string]interface{}{
		"database": dbResult,
		"cache":    cacheStats,
		"system": map[string]interface{}{
			"uptime":        uptime.String(),
			"uptimeSeconds": int(uptime.Seconds()),
			"goVersion":     runtime.Version(),
			"numGoroutines": runtime.NumGoroutine(),
			"numCPU":        runtime.NumCPU(),
		},
		"memory": map[string]interface{}{
			"allocatedMB":      bToMb(memStats.Alloc),
			"totalAllocatedMB": bToMb(memStats.TotalAlloc),
			"systemMB":         bToMb(memStats.Sys),
			"gcRuns":           memStats.NumGC,
		},
	}
}

var startTime = time.Now() // Add this at package level

func checkDatabaseHealth() map[string]interface{} {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		}
	}

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		}
	}

	// Get connection stats
	stats := sqlDB.Stats()

	// Count records
	var carCount int64
	var imageCount int64
	db.DB.Model(&types.Car{}).Count(&carCount)
	db.DB.Model(&types.CarImage{}).Count(&imageCount)

	return map[string]interface{}{
		"status": "healthy",
		"connectionStats": map[string]interface{}{
			"openConnections": stats.OpenConnections,
			"inUse":           stats.InUse,
			"idle":            stats.Idle,
		},
		"records": map[string]interface{}{
			"cars":   carCount,
			"images": imageCount,
		},
	}
}

func getCacheStats() map[string]interface{} {
	// You'll need to add these methods to your cache package
	return map[string]interface{}{
		"status":     "active",
		"entries":    cache.GetCacheSize(),
		"hitRate":    cache.GetHitRate(),
		"lastUpdate": cache.GetLastUpdate("all_cars"),
	}
}

func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}
