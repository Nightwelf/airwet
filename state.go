package main

type State struct {
	Zones         map[int]bool `json:"zones"`
	SystemRequest bool         `json:"system_request"`
	Register      uint64       `json:"register"`
	InvalidZones  []int        `json:"invalid_zones"`
}
