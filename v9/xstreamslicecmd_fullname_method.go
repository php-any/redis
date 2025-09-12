package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdFullNameMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XStreamSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XStreamSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XStreamSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XStreamSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XStreamSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XStreamSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
