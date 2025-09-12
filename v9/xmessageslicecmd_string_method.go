package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdStringMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XMessageSliceCmdStringMethod) GetName() string               { return "string" }
func (h *XMessageSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XMessageSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XMessageSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XMessageSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XMessageSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
