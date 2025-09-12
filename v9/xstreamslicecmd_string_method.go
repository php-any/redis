package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdStringMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XStreamSliceCmdStringMethod) GetName() string               { return "string" }
func (h *XStreamSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XStreamSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XStreamSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XStreamSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XStreamSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
