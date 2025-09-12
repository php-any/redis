package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdStringMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterSlotsCmdStringMethod) GetName() string               { return "string" }
func (h *ClusterSlotsCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterSlotsCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ClusterSlotsCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterSlotsCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterSlotsCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
