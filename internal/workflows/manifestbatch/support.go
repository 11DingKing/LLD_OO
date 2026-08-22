package manifestbatch

func ValidTransition(from, to string) bool { return from != to && from != "" && to != "" }
