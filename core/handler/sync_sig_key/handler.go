package syncsigkey

import (
	"github.com/erashaperavm/BartmossRoar/core/handler"
)


type SyncSigKeyHandler struct {

}

func (ssk *SyncSigKeyHandler) Handle(content []byte) error {
	return nil //todo impl me
}

func (ssk *SyncSigKeyHandler) Description() string {
	return "" //todo impl me
}

var _ handler.Handler = (*SyncSigKeyHandler)(nil)