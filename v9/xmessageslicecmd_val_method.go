package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdValMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *XMessageSliceCmdValMethod) GetName() string               { return "val" }
func (h *XMessageSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XMessageSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *XMessageSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XMessageSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XMessageSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
