package domains

type Paginate struct {
	Offset  uint64
	Limit   uint64
	HasMore bool
}
