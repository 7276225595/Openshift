package main

import (
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Flight struct {
	ID            string  `json:"id"`
	From          string  `json:"from"`
	To            string  `json:"to"`
	Airline       string  `json:"airline"`
	DepartureTime string  `json:"departure_time"`
	ArrivalTime   string  `json:"arrival_time"`
	Duration      string  `json:"duration"`
	Price         float64 `json:"price"`
	Class         string  `json:"class"`
	Seats         int     `json:"seats"`
	Stops         int     `json:"stops"`
}

type Booking struct {
	ID           string  `json:"id"`
	FlightID     string  `json:"flight_id"`
	PassengerName string `json:"passenger_name"`
	Email        string  `json:"email"`
	Seats        int     `json:"seats"`
	TotalPrice   float64 `json:"total_price"`
	BookedAt     string  `json:"booked_at"`
	Status       string  `json:"status"`
}

type SearchRequest struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Date    string `json:"date"`
	Seats   int    `json:"seats"`
	Class   string `json:"class"`
}

type BookingRequest struct {
	FlightID      string `json:"flight_id"`
	PassengerName string `json:"passenger_name"`
	Email         string `json:"email"`
	Seats         int    `json:"seats"`
}

var flightsDB = []Flight{
	{ID: "AI101", From: "DEL", To: "BOM", Airline: "Air India", DepartureTime: "06:00", ArrivalTime: "08:15", Duration: "2h 15m", Price: 4500, Class: "Economy", Seats: 42, Stops: 0},
	{ID: "6E202", From: "DEL", To: "BOM", Airline: "IndiGo", DepartureTime: "09:30", ArrivalTime: "11:40", Duration: "2h 10m", Price: 3800, Class: "Economy", Seats: 28, Stops: 0},
	{ID: "SG303", From: "DEL", To: "BOM", Airline: "SpiceJet", DepartureTime: "13:15", ArrivalTime: "15:35", Duration: "2h 20m", Price: 3200, Class: "Economy", Seats: 15, Stops: 0},
	{ID: "AI404", From: "DEL", To: "BOM", Airline: "Air India", DepartureTime: "18:45", ArrivalTime: "21:00", Duration: "2h 15m", Price: 6800, Class: "Business", Seats: 8, Stops: 0},
	{ID: "UK505", From: "BOM", To: "BLR", Airline: "Vistara", DepartureTime: "07:00", ArrivalTime: "08:30", Duration: "1h 30m", Price: 3100, Class: "Economy", Seats: 35, Stops: 0},
	{ID: "6E606", From: "BOM", To: "BLR", Airline: "IndiGo", DepartureTime: "11:20", ArrivalTime: "12:55", Duration: "1h 35m", Price: 2700, Class: "Economy", Seats: 22, Stops: 0},
	{ID: "AI707", From: "DEL", To: "BLR", Airline: "Air India", DepartureTime: "08:00", ArrivalTime: "11:00", Duration: "3h 00m", Price: 5500, Class: "Economy", Seats: 30, Stops: 0},
	{ID: "6E808", From: "DEL", To: "HYD", Airline: "IndiGo", DepartureTime: "10:00", ArrivalTime: "12:30", Duration: "2h 30m", Price: 4200, Class: "Economy", Seats: 18, Stops: 0},
	{ID: "SG909", From: "BOM", To: "DEL", Airline: "SpiceJet", DepartureTime: "14:00", ArrivalTime: "16:20", Duration: "2h 20m", Price: 3500, Class: "Economy", Seats: 25, Stops: 0},
	{ID: "UK010", From: "BLR", To: "DEL", Airline: "Vistara", DepartureTime: "20:00", ArrivalTime: "23:00", Duration: "3h 00m", Price: 7200, Class: "Business", Seats: 6, Stops: 0},
	{ID: "AI111", From: "HYD", To: "BOM", Airline: "Air India", DepartureTime: "16:30", ArrivalTime: "18:00", Duration: "1h 30m", Price: 3300, Class: "Economy", Seats: 40, Stops: 0},
	{ID: "6E212", From: "MAA", To: "DEL", Airline: "IndiGo", DepartureTime: "05:45", ArrivalTime: "08:30", Duration: "2h 45m", Price: 4100, Class: "Economy", Seats: 33, Stops: 0},
}

var bookingsDB []Booking

func generateID() string {
	return "BK" + strconv.Itoa(rand.Intn(900000)+100000)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	r := gin.Default()

	r.Static("/static", "./static")
	r.StaticFile("/", "./static/index.html")

	api := r.Group("/api")

	api.GET("/airports", func(c *gin.Context) {
		airports := []gin.H{
			{"code": "DEL", "name": "Indira Gandhi International", "city": "Delhi"},
			{"code": "BOM", "name": "Chhatrapati Shivaji Maharaj", "city": "Mumbai"},
			{"code": "BLR", "name": "Kempegowda International", "city": "Bengaluru"},
			{"code": "HYD", "name": "Rajiv Gandhi International", "city": "Hyderabad"},
			{"code": "MAA", "name": "Chennai International", "city": "Chennai"},
			{"code": "CCU", "name": "Netaji Subhas Chandra Bose", "city": "Kolkata"},
		}
		c.JSON(http.StatusOK, airports)
	})

	api.POST("/search", func(c *gin.Context) {
		var req SearchRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		var results []Flight
		for _, f := range flightsDB {
			if f.From == req.From && f.To == req.To {
				if req.Class != "" && req.Class != "Any" && f.Class != req.Class {
					continue
				}
				if req.Seats > 0 && f.Seats < req.Seats {
					continue
				}
				results = append(results, f)
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"flights": results,
			"count":   len(results),
			"from":    req.From,
			"to":      req.To,
		})
	})

	api.POST("/book", func(c *gin.Context) {
		var req BookingRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		var selectedFlight *Flight
		for i, f := range flightsDB {
			if f.ID == req.FlightID {
				selectedFlight = &flightsDB[i]
				break
			}
		}

		if selectedFlight == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Flight not found"})
			return
		}

		if selectedFlight.Seats < req.Seats {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Not enough seats available"})
			return
		}

		selectedFlight.Seats -= req.Seats

		booking := Booking{
			ID:            generateID(),
			FlightID:      req.FlightID,
			PassengerName: req.PassengerName,
			Email:         req.Email,
			Seats:         req.Seats,
			TotalPrice:    selectedFlight.Price * float64(req.Seats),
			BookedAt:      time.Now().Format("2006-01-02 15:04:05"),
			Status:        "Confirmed",
		}

		bookingsDB = append(bookingsDB, booking)

		c.JSON(http.StatusOK, gin.H{
			"booking": booking,
			"flight":  selectedFlight,
			"message": "Booking confirmed!",
		})
	})

	api.GET("/bookings", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"bookings": bookingsDB,
			"count":    len(bookingsDB),
		})
	})

	api.GET("/booking/:id", func(c *gin.Context) {
		id := c.Param("id")
		for _, b := range bookingsDB {
			if b.ID == id {
				c.JSON(http.StatusOK, b)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
	})

	r.Run(":8080")
}