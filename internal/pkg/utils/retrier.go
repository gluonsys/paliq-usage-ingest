package utils

// RetryFunction
// TODO Will come to it later. Need to make it a little more nuanced
// TODO to support a wider variety of functions.
func RetryFunction(retry func() error, retries int) error {
	var err error = nil
	for i := 0; i < retries; i++ {
		err = retry()
		if err == nil {
			break
		}
	}
	return err
}
