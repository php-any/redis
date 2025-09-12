package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValuesCmdNameMethod struct {
	source *v9src.KeyValuesCmd
}

func (h *KeyValuesCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValuesCmdNameMethod) GetName() string               { return "name" }
func (h *KeyValuesCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValuesCmdNameMethod) GetIsStatic() bool             { return true }
func (h *KeyValuesCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValuesCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValuesCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
