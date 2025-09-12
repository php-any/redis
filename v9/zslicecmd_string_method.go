package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceCmdStringMethod struct {
	source *v9src.ZSliceCmd
}

func (h *ZSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceCmdStringMethod) GetName() string               { return "string" }
func (h *ZSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ZSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
