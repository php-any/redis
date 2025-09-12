package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdStringMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *SliceCmdStringMethod) GetName() string               { return "string" }
func (h *SliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *SliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
