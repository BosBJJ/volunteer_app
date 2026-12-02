package models

type Role int

const (
	VolunteerRole Role = iota
	EventCoordinatorRole
	AdminRole
)

func (r Role) String() string {
	switch r {
	case VolunteerRole:
		return "Volunteer"
	case EventCoordinatorRole:
		return "Event Coordinator"
	case AdminRole:
		return "Administrator"
	default:
		return "invalid role"
	}
}

func (r Role) Valid() bool {
	switch r {
	case VolunteerRole:
		return true
	case EventCoordinatorRole:
		return true
	case AdminRole:
		return true
	default:
		return false
	}
}
