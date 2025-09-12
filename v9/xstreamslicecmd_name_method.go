package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdNameMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XStreamSliceCmdNameMethod) GetName() string               { return "name" }
func (h *XStreamSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XStreamSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XStreamSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XStreamSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XStreamSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
