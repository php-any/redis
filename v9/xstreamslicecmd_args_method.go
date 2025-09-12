package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdArgsMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XStreamSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *XStreamSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XStreamSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XStreamSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XStreamSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XStreamSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
