package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdValMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *SliceCmdValMethod) GetName() string               { return "val" }
func (h *SliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *SliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
