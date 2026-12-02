package structs

// Record is one row of the dataset.
type Record struct {
	Name  string
	Score int
}

// ByScore sorts records by Score descending, then Name ascending.
// It must implement sort.Interface.
type ByScore []Record

// Len returns the number of records.
//
// TODO: implement.
func (b ByScore) Len() int {
	return 0
}

// Less reports whether record i must sort before record j.
//
// TODO: implement: Score descending, ties by Name ascending.
func (b ByScore) Less(i, j int) bool {
	return false
}

// Swap exchanges records i and j.
//
// TODO: implement.
func (b ByScore) Swap(i, j int) {
}

// SortRecords returns a new slice sorted with the ByScore ordering.
// The input slice must not be modified.
//
// TODO: implement.
func SortRecords(recs []Record) []Record {
	return nil
}
