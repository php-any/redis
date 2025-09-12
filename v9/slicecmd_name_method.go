package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdNameMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *SliceCmdNameMethod) GetName() string               { return "name" }
func (h *SliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *SliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
