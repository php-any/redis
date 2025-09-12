package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValueSliceCmdArgsMethod struct {
	source *v9src.KeyValueSliceCmd
}

func (h *KeyValueSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValueSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *KeyValueSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValueSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *KeyValueSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValueSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValueSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
