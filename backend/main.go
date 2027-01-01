package main

import (
	"context"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var reportsCol *mongo.Collection

func connectMongo() {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		log.Fatal("MONGODB_URI is required")
	}
	dbName := os.Getenv("MONGODB_DB")
	if dbName == "" {
		dbName = "blue_lost_and_found"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("Mongo connect error: %v", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("Mongo ping error: %v", err)
	}

	reportsCol = client.Database(dbName).Collection("reports")
	log.Printf("Connected to MongoDB database: %s", dbName)

	count, err := reportsCol.CountDocuments(ctx, bson.M{})
	if err == nil && count == 0 {
		docs := generateSeedReports()
		if _, err := reportsCol.InsertMany(ctx, docs); err != nil {
			log.Printf("Seed warning: %v", err)
		} else {
			log.Printf("Seeded %d lost & found reports into %s.reports", len(docs), dbName)
		}
	}
}

func fetchAllReports(ctx context.Context) ([]Report, error) {
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cur, err := reportsCol.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var list []Report
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func main() {
	_ = godotenv.Load()
	connectMongo()

	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PATCH, DELETE, OPTIONS",
	}))

	app.Get("/api/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true, "app": "blue-lost-and-found", "db": os.Getenv("MONGODB_DB")})
	})

	app.Get("/api/reports", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		filter := bson.M{}
		if t := strings.TrimSpace(c.Query("type")); t == "lost" || t == "found" {
			filter["type"] = t
		}
		if s := strings.TrimSpace(c.Query("status")); s == "open" || s == "reunited" {
			filter["status"] = s
		}
		if q := strings.TrimSpace(c.Query("q")); q != "" {
			regex := primitive.Regex{Pattern: q, Options: "i"}
			filter["$or"] = []bson.M{
				{"item": regex},
				{"colour": regex},
				{"brand": regex},
				{"place": regex},
				{"description": regex},
			}
		}

		opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(200)
		cur, err := reportsCol.Find(ctx, filter, opts)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer cur.Close(ctx)

		var reports []Report
		if err := cur.All(ctx, &reports); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		if reports == nil {
			reports = []Report{}
		}
		return c.JSON(reports)
	})

	app.Post("/api/reports", func(c *fiber.Ctx) error {
		var req CreateReportRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Type = strings.ToLower(strings.TrimSpace(req.Type))
		if req.Type != "lost" && req.Type != "found" {
			req.Type = "lost"
		}
		if strings.TrimSpace(req.Item) == "" || strings.TrimSpace(req.Place) == "" {
			return c.Status(400).JSON(fiber.Map{"error": "item and place are required"})
		}
		if req.Time == "" {
			req.Time = "Just now"
		}

		report := Report{
			ID:          primitive.NewObjectID(),
			Type:        req.Type,
			Item:        strings.TrimSpace(req.Item),
			Colour:      strings.TrimSpace(req.Colour),
			Brand:       strings.TrimSpace(req.Brand),
			Place:       strings.TrimSpace(req.Place),
			Time:        strings.TrimSpace(req.Time),
			Description: strings.TrimSpace(req.Description),
			Contact:     strings.TrimSpace(req.Contact),
			Status:      "open",
			CreatedAt:   time.Now(),
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if _, err := reportsCol.InsertOne(ctx, report); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		all, err := fetchAllReports(ctx)
		if err != nil {
			return c.Status(201).JSON(fiber.Map{"report": report, "matches": []MatchResult{}})
		}
		matches := findMatches(report, all)
		if matches == nil {
			matches = []MatchResult{}
		}

		return c.Status(201).JSON(fiber.Map{
			"report":  report,
			"matches": matches,
		})
	})

	app.Get("/api/reports/:id/matches", func(c *fiber.Ctx) error {
		oid, err := primitive.ObjectIDFromHex(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid report ID"})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		var target Report
		if err := reportsCol.FindOne(ctx, bson.M{"_id": oid}).Decode(&target); err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
		}

		all, err := fetchAllReports(ctx)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		matches := findMatches(target, all)
		if matches == nil {
			matches = []MatchResult{}
		}
		return c.JSON(fiber.Map{"report": target, "matches": matches})
	})

	app.Patch("/api/reports/:id/reunite", func(c *fiber.Ctx) error {
		oid, err := primitive.ObjectIDFromHex(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid report ID"})
		}
		var body struct {
			MatchedWith string `json:"matchedWith"`
		}
		_ = c.BodyParser(&body)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		update := bson.M{"$set": bson.M{"status": "reunited", "matchedWith": body.MatchedWith}}
		var updated Report
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
		if err := reportsCol.FindOneAndUpdate(ctx, bson.M{"_id": oid}, update, opts).Decode(&updated); err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
		}

		if body.MatchedWith != "" {
			if matchOID, err := primitive.ObjectIDFromHex(body.MatchedWith); err == nil {
				_, _ = reportsCol.UpdateOne(ctx, bson.M{"_id": matchOID}, bson.M{"$set": bson.M{"status": "reunited", "matchedWith": oid.Hex()}})
			}
		}

		return c.JSON(updated)
	})

	app.Get("/api/insights", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		all, err := fetchAllReports(ctx)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		lostCounts := map[string]int{}
		hotspotCounts := map[string]int{}
		lostTotal, foundTotal, reunitedTotal := 0, 0, 0

		for _, r := range all {
			if r.Type == "lost" {
				lostTotal++
				itemKey := strings.Title(canonicalItem(r.Item))
				if itemKey != "" {
					lostCounts[itemKey]++
				}
			} else {
				foundTotal++
			}
			if r.Status == "reunited" {
				reunitedTotal++
			}
			if r.Place != "" {
				hotspotCounts[r.Place]++
			}
		}

		toSorted := func(m map[string]int, limit int) []CountStat {
			var arr []CountStat
			for k, v := range m {
				arr = append(arr, CountStat{Name: k, Count: v})
			}
			sort.Slice(arr, func(i, j int) bool { return arr[i].Count > arr[j].Count })
			if limit > 0 && len(arr) > limit {
				arr = arr[:limit]
			}
			return arr
		}

		return c.JSON(InsightsResponse{
			TotalReports:  len(all),
			LostCount:     lostTotal,
			FoundCount:    foundTotal,
			ReunitedCount: reunitedTotal,
			TopLostItems:  toSorted(lostCounts, 3),
			TopHotspots:   toSorted(hotspotCounts, 3),
			AllHotspots:   toSorted(hotspotCounts, 0),
		})
	})

	app.Post("/api/seed", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = reportsCol.DeleteMany(ctx, bson.M{})
		docs := generateSeedReports()
		if _, err := reportsCol.InsertMany(ctx, docs); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"seeded": len(docs)})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}
	log.Printf("Blue Lost & Found API listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
