package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdFullNameMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XMessageSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XMessageSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XMessageSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XMessageSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XMessageSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XMessageSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
