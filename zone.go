package main

type Zone struct {
	ID      int
	Hum     *float64 // nil означает отсутствие показания
	Target  float64
	Enabled bool
}
