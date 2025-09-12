package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValueSliceCmdNameMethod struct {
	source *v9src.KeyValueSliceCmd
}

func (h *KeyValueSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValueSliceCmdNameMethod) GetName() string               { return "name" }
func (h *KeyValueSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValueSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *KeyValueSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValueSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValueSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
