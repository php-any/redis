package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValuesCmdResultMethod struct {
	source *v9src.KeyValuesCmd
}

func (h *KeyValuesCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1, ret2 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1), data.NewAnyValue(ret2)}), nil
}

func (h *KeyValuesCmdResultMethod) GetName() string               { return "result" }
func (h *KeyValuesCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValuesCmdResultMethod) GetIsStatic() bool             { return true }
func (h *KeyValuesCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValuesCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValuesCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
