package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("Add failed")
	}
}

func TestSub(t *testing.T) {
	if Sub(10, 4) != 6 {
		t.Fatal("Sub failed")
	}
}

func TestMul(t *testing.T) {
	if Mul(3, 4) != 12 {
		t.Fatal("Mul failed")
	}
}

func TestDiv(t *testing.T) {
	v, err := Div(10, 2)
	if err != nil || v != 5 {
		t.Fatal("Div failed")
	}
}

func TestDivZero(t *testing.T) {
	if _, err := Div(1, 0); err == nil {
		t.Fatal("expected error on division by zero")
	}
}
