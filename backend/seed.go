package main

import (
	"fmt"
	"math/rand"
	"time"
)

func generateSeedReports() []interface{} {
	rng := rand.New(rand.NewSource(42))

	items := []struct {
		name   string
		brands []string
		descs  []string
	}{
		{"Water Bottle", []string{"Milton", "HydroFlask", "Cello", "Stanley", "Unbranded"}, []string{"Insulated steel bottle with a few stickers", "Matte finish sports sipper", "750ml bottle left near the desk"}},
		{"ID Card", []string{"Campus ID", "University Badge"}, []string{"Student ID card on a blue lanyard", "Laminated ID card in a clear sleeve", "Campus access card"}},
		{"Charger", []string{"Apple", "Samsung", "Anker", "OnePlus", "Belkin"}, []string{"65W USB-C fast charger with braided cable", "White laptop power adapter", "Compact wall charger"}},
		{"Hoodie", []string{"H&M", "Nike", "Zara", "Puma", "Uniqlo"}, []string{"Pullover hoodie with front pocket", "Zip-up fleece hoodie", "Oversized cotton hoodie"}},
		{"Earbuds", []string{"Apple AirPods", "Sony", "Boat", "JBL", "Nothing"}, []string{"Wireless earbuds in charging case", "True wireless buds with silicone tips"}},
		{"Notebook", []string{"Classmate", "Moleskine", "Muji"}, []string{"Spiral-bound lecture notebook", "Hardcover ruled notebook with sticky notes"}},
		{"Wallet", []string{"Fossil", "Wildcraft", "Tommy Hilfiger", "Unbranded"}, []string{"Slim bifold wallet", "Zippered card holder"}},
		{"Glasses", []string{"Lenskart", "Ray-Ban", "Titan"}, []string{"Thin metal frame spectacles in hard case", "Wayfarer style glasses"}},
		{"Keys", []string{"Unbranded", "Yale"}, []string{"Bunch of 3 keys with a metal carabiner", "Hostel room key with tag"}},
		{"Umbrella", []string{"Decathlon", "Citizen", "Unbranded"}, []string{"Compact folding umbrella", "Windproof travel umbrella"}},
		{"Backpack", []string{"Wildcraft", "Skybags", "American Tourister", "Nike"}, []string{"Medium laptop backpack with side bottle pocket", "Everyday canvas daypack"}},
	}

	colours := []string{"Black", "Blue", "Navy", "Grey", "White", "Red", "Green", "Silver", "Brown", "Yellow"}
	places := []string{"Main Library", "Central Canteen", "Block A Lecture Hall", "Sports Complex", "Computer Lab 2", "Student Center", "Auditorium", "Hostel Gate"}
	timeLabels := []string{"Today 9:15 am", "Today 11:30 am", "Today 1:10 pm", "Yesterday 4:00 pm", "Yesterday 2:30 pm", "2 days ago 5:00 pm", "3 days ago 10:45 am"}
	contacts := []string{"desk@campus-lostfound.edu", "security-desk@campus.edu", "student-help@campus.edu"}

	var docs []interface{}

	// Anchor records so Level 2 ("navy bottle" -> "blue water bottle") and 90-min Gate ("grey hoodie, library, yesterday 4 pm") always have realistic matches
	anchors := []Report{
		{Type: "found", Item: "Blue Water Bottle", Colour: "Blue", Brand: "Milton", Place: "Main Library", Time: "Today 10:30 am", Description: "Found a blue insulated water bottle near the 2nd floor reading table", Contact: "library-desk@campus.edu", Status: "open", CreatedAt: time.Now().Add(-2 * time.Hour)},
		{Type: "found", Item: "Grey Hoodie", Colour: "Grey", Brand: "Nike", Place: "Main Library", Time: "Yesterday 4:15 pm", Description: "Left on a study chair near the quiet zone", Contact: "library-desk@campus.edu", Status: "open", CreatedAt: time.Now().Add(-18 * time.Hour)},
		{Type: "found", Item: "Charger", Colour: "White", Brand: "Apple", Place: "Block A Lecture Hall", Time: "Today 11:00 am", Description: "USB-C MacBook charger left at front row socket", Contact: "blocka-desk@campus.edu", Status: "open", CreatedAt: time.Now().Add(-3 * time.Hour)},
		{Type: "found", Item: "ID Card", Colour: "Blue", Brand: "Campus ID", Place: "Central Canteen", Time: "Today 1:20 pm", Description: "Student ID card on a blue lanyard found near billing counter", Contact: "canteen-desk@campus.edu", Status: "open", CreatedAt: time.Now().Add(-1 * time.Hour)},
	}
	for _, a := range anchors {
		docs = append(docs, a)
	}

	for i := len(anchors); i < 150; i++ {
		// Weight top 3 items (Water Bottle, ID Card, Charger) and top 3 hotspots (Main Library, Central Canteen, Block A Lecture Hall)
		itemIdx := rng.Intn(len(items))
		if rng.Intn(100) < 55 {
			itemIdx = rng.Intn(3)
		}
		placeIdx := rng.Intn(len(places))
		if rng.Intn(100) < 60 {
			placeIdx = rng.Intn(3)
		}

		it := items[itemIdx]
		col := colours[rng.Intn(len(colours))]
		brand := it.brands[rng.Intn(len(it.brands))]
		desc := it.descs[rng.Intn(len(it.descs))]
		place := places[placeIdx]
		tLabel := timeLabels[rng.Intn(len(timeLabels))]

		repType := "lost"
		if i%2 == 1 {
			repType = "found"
		}
		status := "open"
		if rng.Intn(100) < 18 {
			status = "reunited"
		}

		docs = append(docs, Report{
			Type:        repType,
			Item:        it.name,
			Colour:      col,
			Brand:       brand,
			Place:       place,
			Time:        tLabel,
			Description: fmt.Sprintf("%s %s (%s)", col, desc, brand),
			Contact:     contacts[rng.Intn(len(contacts))],
			Status:      status,
			CreatedAt:   time.Now().Add(-time.Duration(rng.Intn(168)) * time.Hour),
		})
	}

	return docs
}
