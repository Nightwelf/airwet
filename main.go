package main

import (
	"encoding/json"
	"log"
	"os"
)

func main() {
	zones := []Zone{
		{1, new(35.0), 45, true},
		{2, new(48.0), 50, true},
		{3, new(60.0), 50, true},
		{4, new(30.0), 45, false},
		{5, nil, 45, true},
		{6, new(150.0), 50, true},
	}
	previousState := map[int]bool{1: false, 2: true, 3: true, 4: false, 5: false, 6: false}
	resultState, err := CalculateZonesState(zones, previousState, 5)
	if err != nil {
		log.Fatal(err)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(resultState); err != nil {
		log.Fatal(err)
	}
}
