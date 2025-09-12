package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValuesCmdStringMethod struct {
	source *v9src.KeyValuesCmd
}

func (h *KeyValuesCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValuesCmdStringMethod) GetName() string               { return "string" }
func (h *KeyValuesCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValuesCmdStringMethod) GetIsStatic() bool             { return true }
func (h *KeyValuesCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValuesCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValuesCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
