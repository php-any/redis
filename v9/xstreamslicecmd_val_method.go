package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdValMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *XStreamSliceCmdValMethod) GetName() string               { return "val" }
func (h *XStreamSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XStreamSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *XStreamSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XStreamSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XStreamSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
