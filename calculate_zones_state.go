package main

import (
	"fmt"
	"math"
)

// CalculateZonesState вычисляет запросы на увлажнение за один цикл управления.
// При первом опросе previousState может быть nil.
func CalculateZonesState(zones []Zone, previousState map[int]bool, hysteresis float64) (State, error) {
	if hysteresis < 0 || math.IsNaN(hysteresis) || math.IsInf(hysteresis, 0) {
		return State{}, fmt.Errorf("недопустимый гистерезис %g", hysteresis)
	}
	resultState := State{Zones: make(map[int]bool, len(zones)), InvalidZones: []int{}}
	for _, zone := range zones {

		// Допустимые ID определяются разрядностью регистра uint64.
		// При сдвиге на 64 бита и более маска обнулится без ошибки.
		if zone.ID < 1 || zone.ID > 64 {
			return State{}, fmt.Errorf("ID зоны %d вне диапазона 1–64", zone.ID)
		}

		// Зоны с одинаковым ID занимали бы один и тот же бит регистра.
		if _, exists := resultState.Zones[zone.ID]; exists {
			return State{}, fmt.Errorf("повторяется ID зоны %d", zone.ID)
		}

		// По умолчанию запрос на увлажнение отсутствует.
		// Формируем его только после прохождения всех проверок.
		resultState.Zones[zone.ID] = false

		// Если показание отсутствует или недостоверно, отмечаем зону как неисправную.
		if zone.Hum == nil || math.IsNaN(*zone.Hum) || *zone.Hum < 1 || *zone.Hum > 99 {
			resultState.InvalidZones = append(resultState.InvalidZones, zone.ID)
			continue
		}

		// Пропускаем отключённые зоны и зоны с достигнутой или некорректной уставкой.
		if !zone.Enabled || *zone.Hum >= zone.Target || math.IsNaN(zone.Target) || math.IsInf(zone.Target, 0) {
			continue
		}

		// Только ранее выключенная зона ждёт нижнего порога.
		wasOn, known := previousState[zone.ID]
		if known && !wasOn && *zone.Hum > zone.Target-hysteresis {
			continue
		}
		resultState.Zones[zone.ID] = true

		// Нумерация зон начинается с 1, битов - с 0.
		bitPosition := zone.ID - 1

		// Формируем маску с единицей в позиции текущей зоны.
		bitMask := uint64(1) << bitPosition

		// Устанавливаем бит зоны, сохраняя остальные биты регистра.
		resultState.Register |= bitMask

	}
	resultState.SystemRequest = resultState.Register != 0
	return resultState, nil
}
