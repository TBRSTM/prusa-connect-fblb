package httpapi

// exampleJobWeights is a month of a two-printer farm, for the published sample.
func exampleJobWeights() JobWeights {
	return JobWeights{
		Prints: 14,
		Grams:  1265.5,
		Devices: []DeviceWeight{
			{DeviceID: "9f2a4c18-6d3b-4e07-b5a1-8c0f2d7e4b93", Prints: 9, Grams: 930.25},
			{DeviceID: "3c71e0b2-55a4-4d8e-9b1f-2a6d7c8e9f01", Prints: 5, Grams: 335.25},
		},
		Categories: []CategoryWeight{
			{ProjectType: "business", FilamentOwner: "business", Prints: 10, Grams: 1100},
			{ProjectType: "personal", FilamentOwner: "personal", Prints: 3, Grams: 150.5},
			{ProjectType: "", FilamentOwner: "", Prints: 1, Grams: 15},
		},
	}
}
