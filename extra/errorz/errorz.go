package errorz

type TypedTxErr struct {
	Status int
	Code   int
}

func (e *TypedTxErr) Error() string {
	return "erro"
}
