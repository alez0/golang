package conc

// ProcessAll applies work to every job and returns the results in the
// original order, using at most `workers` concurrent calls.
//
// TODO: implement with goroutines and a WaitGroup (race-free).
// The tests in worker-pool_test.go are the contract.
func ProcessAll(jobs []int, workers int, work func(int) int) []int {
	return nil
}
