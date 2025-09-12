package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientSyncMethod struct {
	source *v9src.Client
}

func (h *ClientSyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	h.source.Sync(ctx.GoContext())
	return nil, nil
}

func (h *ClientSyncMethod) GetName() string            { return "sync" }
func (h *ClientSyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientSyncMethod) GetIsStatic() bool          { return true }
func (h *ClientSyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientSyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientSyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
