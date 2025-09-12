package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdFullNameMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *StringSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *StringSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *StringSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
