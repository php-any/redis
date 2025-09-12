package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterSlotsMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterSlotsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterSlots(ctx.GoContext())
	return data.NewClassValue(NewClusterSlotsCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterSlotsMethod) GetName() string            { return "clusterSlots" }
func (h *ConnClusterSlotsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterSlotsMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterSlotsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterSlotsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterSlotsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
