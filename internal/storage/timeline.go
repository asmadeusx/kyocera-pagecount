package storage

import (
	"sort"
	"time"
)

// TimelineCell — ячейка колонки-даты для одного принтера
type TimelineCell struct {
	HasValue bool `json:"has_value"`
	Value    int  `json:"value"`
	HasDelta bool `json:"has_delta"`
	Delta    int  `json:"delta"`
}

// Timeline — общая ось дат (последние maxCols дней опросов) + ячейки по IP
type Timeline struct {
	Dates []string                  `json:"dates"`
	Cells map[string][]TimelineCell `json:"cells"`
}

const dayFormat = "02.01.2006"

// BuildTimeline строит таблицу «принтер × последние дни опросов».
// Для каждого дня берётся последний снимок этого дня;
// дельта считается относительно предыдущей колонки, где у принтера есть данные.
func BuildTimeline(printers []Printer, maxCols int) Timeline {
	daySet := map[string]bool{}
	for _, p := range printers {
		for _, s := range p.History {
			daySet[s.Date.Format(dayFormat)] = true
		}
	}

	days := make([]string, 0, len(daySet))
	for d := range daySet {
		days = append(days, d)
	}
	sort.Slice(days, func(i, j int) bool {
		ti, _ := time.Parse(dayFormat, days[i])
		tj, _ := time.Parse(dayFormat, days[j])
		return ti.Before(tj)
	})
	if len(days) > maxCols {
		days = days[len(days)-maxCols:]
	}

	t := Timeline{
		Dates: days,
		Cells: make(map[string][]TimelineCell, len(printers)),
	}

	for _, p := range printers {
		perDay := map[string]int{}
		for _, s := range p.History {
			perDay[s.Date.Format(dayFormat)] = s.Count
		}

		cells := make([]TimelineCell, 0, len(days))
		lastKnown := 0
		have := false
		for _, d := range days {
			c := TimelineCell{}
			if v, ok := perDay[d]; ok {
				c.HasValue = true
				c.Value = v
				if have {
					c.HasDelta = true
					c.Delta = v - lastKnown
				}
				lastKnown = v
				have = true
			}
			cells = append(cells, c)
		}
		t.Cells[p.IP] = cells
	}

	return t
}
