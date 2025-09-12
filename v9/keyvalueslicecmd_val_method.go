package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValueSliceCmdValMethod struct {
	source *v9src.KeyValueSliceCmd
}

func (h *KeyValueSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValueSliceCmdValMethod) GetName() string               { return "val" }
func (h *KeyValueSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValueSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *KeyValueSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValueSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValueSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
