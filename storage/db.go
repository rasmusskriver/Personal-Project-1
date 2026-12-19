package storage

type DB struct {
	data map[string][]byte
}

func New() *DB {
	return &DB{
		data: make(map[string][]byte),
	}
}

func Set() {
	print(test)
}
