package utils

func Keys(inMap map[string]interface{}) []string {
	keys := make([]string, len(inMap))
	i := 0
	for k := range inMap {
		keys[i] = k
		i++
	}
	return keys
}
