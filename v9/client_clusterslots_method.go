package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterSlotsMethod struct {
	source *v9src.Client
}

func (h *ClientClusterSlotsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterSlots(ctx.GoContext())
	return data.NewClassValue(NewClusterSlotsCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterSlotsMethod) GetName() string            { return "clusterSlots" }
func (h *ClientClusterSlotsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterSlotsMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterSlotsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterSlotsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterSlotsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
