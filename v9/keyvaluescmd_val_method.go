package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValuesCmdValMethod struct {
	source *v9src.KeyValuesCmd
}

func (h *KeyValuesCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Val()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *KeyValuesCmdValMethod) GetName() string               { return "val" }
func (h *KeyValuesCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValuesCmdValMethod) GetIsStatic() bool             { return true }
func (h *KeyValuesCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValuesCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValuesCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
