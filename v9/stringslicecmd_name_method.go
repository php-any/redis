package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdNameMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *StringSliceCmdNameMethod) GetName() string               { return "name" }
func (h *StringSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *StringSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
