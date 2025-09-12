package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValueSliceCmdResultMethod struct {
	source *v9src.KeyValueSliceCmd
}

func (h *KeyValueSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *KeyValueSliceCmdResultMethod) GetName() string               { return "result" }
func (h *KeyValueSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValueSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *KeyValueSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValueSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValueSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
