package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdArgsMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterSlotsCmdArgsMethod) GetName() string               { return "args" }
func (h *ClusterSlotsCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterSlotsCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ClusterSlotsCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterSlotsCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterSlotsCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
