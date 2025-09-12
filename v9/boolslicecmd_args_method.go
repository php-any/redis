package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolSliceCmdArgsMethod struct {
	source *v9src.BoolSliceCmd
}

func (h *BoolSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *BoolSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *BoolSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
