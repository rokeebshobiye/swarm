package postgresstore

import "testing"

func TestVectorLiteral(t *testing.T) {
	got := VectorLiteral([]float32{0.1, 0.25, 1})
	if got != "[0.1,0.25,1]" {
		t.Fatalf("literal = %q, want [0.1,0.25,1]", got)
	}
}

func TestVectorLiteralEmpty(t *testing.T) {
	got := VectorLiteral(nil)
	if got != "[]" {
		t.Fatalf("literal = %q, want []", got)
	}
}
