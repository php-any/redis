package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdValMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterSlotsCmdValMethod) GetName() string               { return "val" }
func (h *ClusterSlotsCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterSlotsCmdValMethod) GetIsStatic() bool             { return true }
func (h *ClusterSlotsCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterSlotsCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterSlotsCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
