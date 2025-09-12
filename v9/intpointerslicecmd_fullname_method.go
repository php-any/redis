package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntPointerSliceCmdFullNameMethod struct {
	source *v9src.IntPointerSliceCmd
}

func (h *IntPointerSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *IntPointerSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *IntPointerSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntPointerSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *IntPointerSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntPointerSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntPointerSliceCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
