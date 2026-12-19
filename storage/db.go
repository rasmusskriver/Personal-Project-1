package storage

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


