package cnpj

import (
	"errors"
	"testing"
)

func TestNormalize(t *testing.T) {
	got := Normalize("f6.jqc.0z7/r6j2-60")
	if got != "F6JQC0Z7R6J260" {
		t.Fatalf("expected normalized value to be F6JQC0Z7R6J260, got %s", got)
	}
}

func TestFormat(t *testing.T) {
	t.Run("formats numeric", func(t *testing.T) {
		got, err := Format("11444777000161")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != "11.444.777/0001-61" {
			t.Fatalf("expected formatted numeric CNPJ, got %s", got)
		}
	})

	t.Run("formats alphanumeric", func(t *testing.T) {
		got, err := Format("f6jqc0z7r6j260")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != "F6.JQC.0Z7/R6J2-60" {
			t.Fatalf("expected formatted alphanumeric CNPJ, got %s", got)
		}
	})

	t.Run("returns invalid length error", func(t *testing.T) {
		_, err := Format("123")
		if !errors.Is(err, ErrInvalidLength) {
			t.Fatalf("expected ErrInvalidLength, got %v", err)
		}
	})
}

func TestValidate(t *testing.T) {
	t.Run("accepts valid numeric", func(t *testing.T) {
		if !Validate("11444777000161") {
			t.Fatalf("expected valid numeric CNPJ")
		}
	})

	t.Run("accepts valid with punctuation", func(t *testing.T) {
		if !Validate("11.444.777/0001-61") {
			t.Fatalf("expected valid formatted CNPJ")
		}
	})

	t.Run("rejects wrong check digits", func(t *testing.T) {
		if Validate("11444777000162") {
			t.Fatalf("expected invalid CNPJ when check digits do not match")
		}
	})

	t.Run("rejects wrong first check digit", func(t *testing.T) {
		if Validate("11444777000171") {
			t.Fatalf("expected invalid CNPJ when first check digit does not match")
		}
	})

	t.Run("rejects non digit check digits", func(t *testing.T) {
		if Validate("F6JQC0Z7R6J2AB") {
			t.Fatalf("expected invalid CNPJ when check digits are not numeric")
		}
	})

	t.Run("rejects invalid length", func(t *testing.T) {
		if Validate("123") {
			t.Fatalf("expected invalid CNPJ for short input")
		}
	})
}

func TestGenerate(t *testing.T) {
	for i := 0; i < 100; i++ {
		generated := Generate()
		if len(generated) != 14 {
			t.Fatalf("expected generated CNPJ length to be 14, got %d", len(generated))
		}
		if !Validate(generated) {
			t.Fatalf("expected generated CNPJ to be valid, got %s", generated)
		}
	}
}

func TestGenerateFormatted(t *testing.T) {
	generated := GenerateFormatted()
	if len(generated) != 18 {
		t.Fatalf("expected formatted CNPJ length to be 18, got %d", len(generated))
	}
	if !Validate(generated) {
		t.Fatalf("expected generated formatted CNPJ to be valid, got %s", generated)
	}
}

func TestValue(t *testing.T) {
	if value('0') != 0 {
		t.Fatalf("expected value of '0' to be 0, got %d", value('0'))
	}
	if value('A') != 17 {
		t.Fatalf("expected value of 'A' to be 17, got %d", value('A'))
	}
	if value('a') != 17 {
		t.Fatalf("expected value of 'a' to be 17, got %d", value('a'))
	}
}

func TestCalculateDV(t *testing.T) {
	zeros := make([]int, len(weightsDV1))
	if got := calculateDV(zeros, weightsDV1[:]); got != 0 {
		t.Fatalf("expected DV to be 0 when remainder is less than 2, got %d", got)
	}

	ones := make([]int, len(weightsDV1))
	for i := range ones {
		ones[i] = 1
	}
	if got := calculateDV(ones, weightsDV1[:]); got != 8 {
		t.Fatalf("expected DV to be 8 for all ones with DV1 weights, got %d", got)
	}
}
