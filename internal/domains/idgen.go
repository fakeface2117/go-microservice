package domains

type IdGenerator interface {
	New() string
}