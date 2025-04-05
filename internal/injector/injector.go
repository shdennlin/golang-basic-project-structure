package injector

import (
	"github.com/google/wire"

	httpEngine "github.com/redemption-framework/backend/internal/service/http/server/engine"
)

var Set = wire.NewSet(
	wire.Struct(new(Injector), "*"),
)

type Injector struct {
	HttpEngine httpEngine.HttpEngine
}
