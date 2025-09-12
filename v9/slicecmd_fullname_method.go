package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdFullNameMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *SliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *SliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *SliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
