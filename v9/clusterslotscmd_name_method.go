package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdNameMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterSlotsCmdNameMethod) GetName() string               { return "name" }
func (h *ClusterSlotsCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterSlotsCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ClusterSlotsCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterSlotsCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterSlotsCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
