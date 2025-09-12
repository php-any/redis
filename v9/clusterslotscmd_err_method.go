package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdErrMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterSlotsCmdErrMethod) GetName() string               { return "err" }
func (h *ClusterSlotsCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterSlotsCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ClusterSlotsCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterSlotsCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterSlotsCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
