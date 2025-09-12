package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdStringMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *StringSliceCmdStringMethod) GetName() string               { return "string" }
func (h *StringSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *StringSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
