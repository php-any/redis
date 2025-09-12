package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceCmdNameMethod struct {
	source *v9src.ZSliceCmd
}

func (h *ZSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceCmdNameMethod) GetName() string               { return "name" }
func (h *ZSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ZSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
