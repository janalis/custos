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

func TestCPU(t *testing.T) {
	start := CPU()
	calibrate()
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
