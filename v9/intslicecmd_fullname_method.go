package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntSliceCmdFullNameMethod struct {
	source *v9src.IntSliceCmd
}

func (h *IntSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *IntSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *IntSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *IntSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
