package storage

import (
	"testing"
	"time"
)

func TestBuildTimeline(t *testing.T) {
	now := time.Now()
	day := func(offset int) time.Time { return now.AddDate(0, 0, -offset) }

	printers := []Printer{
		{
			IP: "192.168.1.10",
			History: []Snapshot{
				{Date: day(2), Count: 1000},
				{Date: day(1), Count: 1500},
				{Date: day(0), Count: 1503},
			},
		},
		{
			IP: "192.168.1.11", // добавлен позже: нет данных за day(2) и day(1)
			History: []Snapshot{
				{Date: day(0), Count: 200},
			},
		},
	}

	tl := BuildTimeline(printers, 5)

	if len(tl.Dates) != 3 {
		t.Fatalf("ожидалось 3 даты, получено %d", len(tl.Dates))
	}
	if tl.Dates[0] != day(2).Format(dayFormat) || tl.Dates[2] != day(0).Format(dayFormat) {
		t.Errorf("даты не отсортированы: %v", tl.Dates)
	}

	cellsA := tl.Cells["192.168.1.10"]
	if !cellsA[0].HasValue || cellsA[0].HasDelta {
		t.Error("первая колонка должна быть без дельты")
	}
	if !cellsA[1].HasDelta || cellsA[1].Delta != 500 {
		t.Errorf("ожидалась дельта 500, получено %+v", cellsA[1])
	}
	if !cellsA[2].HasDelta || cellsA[2].Delta != 3 {
		t.Errorf("ожидалась дельта 3, получено %+v", cellsA[2])
	}

	cellsB := tl.Cells["192.168.1.11"]
	if cellsB[0].HasValue || cellsB[1].HasValue {
		t.Error("у позднего принтера первые колонки должны быть пустыми")
	}
	if !cellsB[2].HasValue || cellsB[2].Value != 200 || cellsB[2].HasDelta {
		t.Errorf("последняя колонка позднего принтера неверна: %+v", cellsB[2])
	}
}

func TestBuildTimelineMaxCols(t *testing.T) {
	now := time.Now()
	var history []Snapshot
	for i := 9; i >= 0; i-- {
		history = append(history, Snapshot{Date: now.AddDate(0, 0, -i), Count: 100 * (10 - i)})
	}
	tl := BuildTimeline([]Printer{{IP: "192.168.1.1", History: history}}, 5)
	if len(tl.Dates) != 5 {
		t.Fatalf("ожидалось 5 колонок, получено %d", len(tl.Dates))
	}
	if tl.Dates[4] != now.Format(dayFormat) {
		t.Error("последняя колонка должна быть сегодняшним днём")
	}
}
