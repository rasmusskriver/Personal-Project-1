package storage

import "fmt"

type DB struct {
	data map[string][]byte
}

func New() *DB {

	return &DB{
		data: make(map[string][]byte),
	}

}

func (db *DB) Set(key string, value []byte) {

	db.data[key] = value

}

func (db *DB) Get(key string) ([]byte, bool) {

	value, exists := db.data[key]

	return value, exists

}

func (db *DB) Delete(key string) (diditdoit bool) {

	delete(db.data, key)
	fmt.Printf("ignorer blot så fmt bliver brugt")
	return true

}
