package testbudget

import (
	"testing"
	"time"
)

func TestScale(t *testing.T) {
	if f := scale(time.Millisecond, 2*time.Millisecond); f != 1 {
		t.Errorf("faster machine: factor %v, want 1", f)
	}
	if f := scale(6*time.Millisecond, 2*time.Millisecond); f != 3 {
		t.Errorf("3x slower: factor %v, want 3", f)
	}
}

func TestCoverFactor(t *testing.T) {
	if coverFactor("") != 1 || coverFactor("set") != 3 {
		t.Errorf("factors %v, %v", coverFactor(""), coverFactor("set"))
	}
}

func TestOf(t *testing.T) {
	if d := Of(time.Second); d < time.Second {
		t.Errorf("Of shrank the budget: %v", d)
	}
}

func TestRatio(t *testing.T) {
	if r := Ratio(8*time.Second, 2*time.Second-Step); r != 4 {
		t.Errorf("ratio %v, want 4", r)
	}
	if r := Ratio(0, 0); r != 0 {
		t.Errorf("ratio of nothing %v, want 0", r)
	}
}

func TestCPU(t *testing.T) {
	start := CPU()
	for range 20 { // over the steps some systems count in
		calibrate()
	}
	if CPU() <= start {
		t.Errorf("CPU did not advance over a busy loop")
	}
}

func TestCalibrateMemory(t *testing.T) {
	if d := calibrateMemory(); d <= 0 {
		t.Errorf("memory calibration took %v", d)
	}
	// One cycle through every entry: no entry points at itself.
	for i, n := range chain() {
		if int(n) == i {
			t.Fatalf("entry %d points at itself", i)
		}
	}
}

func TestAfter(t *testing.T) {
	start := time.Now()
	<-After(time.Millisecond)
	if time.Since(start) < time.Millisecond {
		t.Error("After fired early")
	}
}

func TestDeadline(t *testing.T) {
	l := NewDeadline(time.Millisecond)
	if l.Passed() {
		t.Fatal("passed at once")
	}
	for !l.Passed() {
		time.Sleep(time.Millisecond)
	}
	if l.scaled < time.Millisecond || !l.Passed() {
		t.Fatalf("scaled %v", l.scaled)
	}
}
