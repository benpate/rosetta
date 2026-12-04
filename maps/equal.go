package maps

// Equal returns TRUE if the two maps are identical, having the same keys with the same values.
func Equal[T comparable](map1 map[string]T, map2 map[string]T) bool {

	// Lengths must be identical
	if len(map1) != len(map2) {
		return false
	}

	// Every key in the first map must be in the second, holding the same value. A missing
	// key reads as the zero value, so it has to be checked for and not just compared.
	for key, value := range map1 {

		other, found := map2[key]

		if !found {
			return false
		}

		if value != other {
			return false
		}
	}

	return true
}

// NotEqual returns TRUE if the two maps are NOT identical
func NotEqual[T comparable](map1 map[string]T, map2 map[string]T) bool {
	return !Equal(map1, map2)
}
