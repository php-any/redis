package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdArgsMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *SliceCmdArgsMethod) GetName() string               { return "args" }
func (h *SliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *SliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
