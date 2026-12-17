package main

import (
	"math"
	"reflect"
	"testing"
)

func TestAssignmentExample(t *testing.T) {
	zones := []Zone{
		{1, new(35.0), 45, true},  // Ниже порога включения 40 %
		{2, new(48.0), 50, true},  // Уже включена, уставка ещё не достигнута
		{3, new(60.0), 50, true},  // Выше уставки
		{4, new(30.0), 45, false}, // Зона отключена
		{5, nil, 45, true},        // Нет показания
		{6, new(150.0), 50, true}, // Вне диапазона 1–99 %
	}
	previousState := map[int]bool{1: false, 2: true, 3: true, 4: false, 5: false, 6: false}
	const hysteresis = 5

	want := State{
		Zones:         map[int]bool{1: true, 2: true, 3: false, 4: false, 5: false, 6: false},
		SystemRequest: true,
		Register:      3, // Установлены биты 0 и 1
		InvalidZones:  []int{5, 6},
	}

	got, err := CalculateZonesState(zones, previousState, hysteresis)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получено %+v, ожидалось %+v", got, want)
	}
}

func TestHysteresis(t *testing.T) {
	var previousState map[int]bool
	for i, step := range []struct {
		hum  float64
		want bool
	}{
		{48, true}, // Первый опрос
		{50, false},
		{48, false},
		{45.1, false},
		{45, true},
		{48, true},
		{51, false},
	} {
		got, err := CalculateZonesState([]Zone{
			{
				1,
				&step.hum,
				50,
				true,
			},
		}, previousState, 5)
		if err != nil {
			t.Fatal(err)
		}
		if got.Zones[1] != step.want || got.SystemRequest != step.want || (got.Register != 0) != step.want {
			t.Fatalf("шаг %d, влажность %g: получено %+v, ожидается запрос %t", i+1, step.hum, got, step.want)
		}
		previousState = got.Zones
	}
}

func TestZoneRequests(t *testing.T) {
	zones := []Zone{
		{64, new(1.0), 50, true},
		{2, new(30.0), 45, false},
		{3, new(99.0), 50, true},
		{4, nil, 50, true},
		{5, new(0.0), 50, true},
		{6, new(100.0), 50, true},
		{7, new(math.NaN()), 50, true},
		{1, new(48.0), 50, true},
	}

	want := State{
		Zones:         map[int]bool{1: true, 2: false, 3: false, 4: false, 5: false, 6: false, 7: false, 64: true},
		SystemRequest: true, Register: 1<<63 | 1, InvalidZones: []int{4, 5, 6, 7},
	}

	got, err := CalculateZonesState(zones, map[int]bool{2: true, 4: true}, 5)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получено %+v, ожидалось %+v", got, want)
	}
}

func TestConfigurationErrors(t *testing.T) {
	for _, zones := range [][]Zone{{{ID: 0}}, {{ID: 65}}, {{ID: 1}, {ID: 1}}} {
		if _, err := CalculateZonesState(zones, nil, 5); err == nil {
			t.Errorf("ожидалась ошибка для %+v", zones)
		}
	}
	if _, err := CalculateZonesState(nil, nil, -1); err == nil {
		t.Error("допущен отрицательный гистерезис")
	}
}
