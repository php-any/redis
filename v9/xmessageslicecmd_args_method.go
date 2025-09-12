package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdArgsMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XMessageSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *XMessageSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XMessageSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XMessageSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XMessageSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XMessageSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
