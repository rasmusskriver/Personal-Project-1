package storage

import "testing"

func TestSetAndGet(t *testing.T) {

	db := New()

	db.Set("besked", []byte("hej"))

	value, ok := db.Get("besked")

	if !ok {

		t.Fatal("forventede at finde nøglen besked")

	}

	if string(value) != "hej" {

		t.Fatalf("fik %q, forventede %q", value, "hej")

	}

}

func TestSetSlice(t *testing.T) {

	db := New()

	value := []byte("hej")

	db.Set("besked", value)

	value[2] = '0'

	value, ok := db.Get("besked")

	if !ok {

		t.Fatal("forventede at finde nøglen besked")

	}

	if string(value) != "hej" {

		t.Fatalf("fik %q, forventede %q", value, "hej")

	}

}
