package receiver

import (
	"github.com/google/wire"

	core "github.com/redemption-framework/backend/internal/receiver/core/v1"
	"github.com/redemption-framework/backend/internal/service/http/server/receiver"
)

var Set = wire.NewSet(
	core.ProvideReceiver,
)

func ProvideReceiverList(core core.Receiver) []receiver.Receiver {
	return []receiver.Receiver{core}
}
