package fit

// Roster is the competitors of a dataset in first-seen order, with the position of each. Its zero value is ready to use.
type Roster[K comparable] struct {
	competitors []K
	positions   map[K]int
}

// Number returns the position of competitor in the roster, appending it when it is new: the first competitor is 0.
func (r *Roster[K]) Number(competitor K) int {
	if position, seen := r.positions[competitor]; seen {
		return position
	}

	position := len(r.competitors)
	if r.positions == nil {
		r.positions = make(map[K]int)
	}

	r.positions[competitor] = position
	r.competitors = append(r.competitors, competitor)

	return position
}

// Competitors returns the competitors in first-seen order. The slice belongs to the roster: read it, never modify it.
func (r *Roster[K]) Competitors() []K { return r.competitors }

// Len returns the number of competitors.
func (r *Roster[K]) Len() int { return len(r.competitors) }

// SelfEqual reports whether key compares equal to itself. The comparable
// constraint does not promise it: a NaN float, and a struct or an array
// holding one, never finds its entry in a map, so a roster would append such
// a key on every call and no fit could find its node again. A dataset checks
// a key with SelfEqual before it records the key, and rejects it otherwise.
// The check is the map lookup itself: the key is put into a map of one entry
// and looked up in it.
func SelfEqual[K comparable](key K) bool {
	_, ok := map[K]struct{}{key: {}}[key]

	return ok
}
