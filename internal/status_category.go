package internal

type StatusCategory uint

func (sc StatusCategory) String() string {
	switch sc {
	case InProgress:
		return "IN_PROGRESS"
	case Done:
		return "DONE"
	}
	return "TO_DO"
}

const (
	ToDo StatusCategory = iota
	InProgress
	Done
)
