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

func TestDelete(t *testing.T) {

	db := New()

	value := []byte("hej")

	db.Set("besked", value)

	db.Delete("besked")

	_, ok := db.Get("besked")

	if ok != false {

		t.Fatal("Fuck det virker, den findes ikke")

	}

}

func TestExists(t *testing.T) {

	db := New()

	value := []byte("hej")

	db.Set("besked", value)

	// t.Log(db.Exists("besked"))
	if db.Exists("besked") == false {
		t.Fatal("Exists fejl")
	}

	db.Delete("besked")

	if db.Exists("besked") == true {

		// t.Log(db.Exists("besked"))
		t.Fatal("Exists fejl")
	}

}


func TestCount(t *testing.T) {

	db := New()

	value := []byte("hej")

	db.Set("besked1", value)
	db.Set("besked2", value)
	db.Set("besked3", value)

	// t.Log(len(db.data))

	if db.Count() != 3 {
		t.Fatal("Count fejl")
	}

}
