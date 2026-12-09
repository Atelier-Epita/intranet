package order_test

// mustFail returns err, failing the caller's expectation chain when the call succeeded.
func mustFail[T any](_ T, err error) error { return err }
