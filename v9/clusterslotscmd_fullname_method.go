package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdFullNameMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterSlotsCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ClusterSlotsCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterSlotsCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ClusterSlotsCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterSlotsCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterSlotsCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
