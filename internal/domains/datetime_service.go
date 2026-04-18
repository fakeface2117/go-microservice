package domains

type DateTimeService struct {
	clock Clock
}

func NewDatetimeService(clock Clock) *DateTimeService {
	return &DateTimeService{clock: clock}
}

func (dt *DateTimeService) CurrentTimestamp() int64 {
	return dt.clock.NowUnix()
}
