package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONSliceCmdFullNameMethod struct {
	source *v9src.JSONSliceCmd
}

func (h *JSONSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *JSONSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *JSONSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
