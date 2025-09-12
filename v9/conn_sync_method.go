package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnSyncMethod struct {
	source *v9src.Conn
}

func (h *ConnSyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	h.source.Sync(ctx.GoContext())
	return nil, nil
}

func (h *ConnSyncMethod) GetName() string            { return "sync" }
func (h *ConnSyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnSyncMethod) GetIsStatic() bool          { return true }
func (h *ConnSyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnSyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnSyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
