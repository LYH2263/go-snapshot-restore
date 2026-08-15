
package snap

type Store struct {
	data    map[string]string
	version int
}

func New() *Store { return &Store{data: map[string]string{}} }

func (s *Store) Put(k, v string) { s.data[k] = v; s.version++ }

func (s *Store) Snapshot() (map[string]string, int) {
	cp := map[string]string{}
	for k, v := range s.data {
		cp[k] = v
	}
	return cp, s.version
}

func (s *Store) Restore(data map[string]string, version int) {
	s.data = map[string]string{}
	for k, v := range data {
		s.data[k] = v
	}
	// BUG: forget version
}

func (s *Store) Version() int { return s.version }
