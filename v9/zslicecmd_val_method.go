package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceCmdValMethod struct {
	source *v9src.ZSliceCmd
}

func (h *ZSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceCmdValMethod) GetName() string               { return "val" }
func (h *ZSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *ZSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
