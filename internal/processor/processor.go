package processor

type Processor interface {
	Process(content interface{}) (interface{}, error)
}
