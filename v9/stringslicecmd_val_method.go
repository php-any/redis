package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdValMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *StringSliceCmdValMethod) GetName() string               { return "val" }
func (h *StringSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *StringSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
