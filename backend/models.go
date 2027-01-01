package main

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Report struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Type        string             `json:"type" bson:"type"` // "lost" or "found"
	Item        string             `json:"item" bson:"item"`
	Colour      string             `json:"colour" bson:"colour"`
	Brand       string             `json:"brand" bson:"brand"`
	Place       string             `json:"place" bson:"place"`
	Time        string             `json:"time" bson:"time"`
	Description string             `json:"description" bson:"description"`
	Contact     string             `json:"contact" bson:"contact"`
	Status      string             `json:"status" bson:"status"` // "open" or "reunited"
	MatchedWith string             `json:"matchedWith,omitempty" bson:"matchedWith,omitempty"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
}

type CreateReportRequest struct {
	Type        string `json:"type"`
	Item        string `json:"item"`
	Colour      string `json:"colour"`
	Brand       string `json:"brand"`
	Place       string `json:"place"`
	Time        string `json:"time"`
	Description string `json:"description"`
	Contact     string `json:"contact"`
}

type MatchResult struct {
	Report  Report   `json:"report"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
}

type CountStat struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type InsightsResponse struct {
	TotalReports  int         `json:"totalReports"`
	LostCount     int         `json:"lostCount"`
	FoundCount    int         `json:"foundCount"`
	ReunitedCount int         `json:"reunitedCount"`
	TopLostItems  []CountStat `json:"topLostItems"`
	TopHotspots   []CountStat `json:"topHotspots"`
	AllHotspots   []CountStat `json:"allHotspots"`
}
