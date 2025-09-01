package pkg

func ExistsInUintArray(value uint, array []uint) bool {
	found := false
	for _, item := range array {
		if item == value {
			found = true
			break
		}
	}
	return found
}

func ExistsInUint16Array(value uint16, array []uint16) bool {
	found := false
	for _, item := range array {
		if item == value {
			found = true
			break
		}
	}
	return found
}
