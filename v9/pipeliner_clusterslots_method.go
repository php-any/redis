package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterSlotsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterSlotsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterSlots(ctx.GoContext())
	return data.NewClassValue(NewClusterSlotsCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterSlotsMethod) GetName() string            { return "clusterSlots" }
func (h *PipelinerClusterSlotsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterSlotsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterSlotsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterSlotsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterSlotsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
