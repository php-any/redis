package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdNameMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XMessageSliceCmdNameMethod) GetName() string               { return "name" }
func (h *XMessageSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XMessageSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XMessageSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XMessageSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XMessageSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
